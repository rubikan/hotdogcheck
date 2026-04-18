package upload

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"mime"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/gen2brain/heic"
	"golang.org/x/image/webp"

	"hotdogcheck/internal/apierr"
)

const (
	formFieldName = "image"
)

var errImageDimensionsExceeded = errors.New("image dimensions exceed limits")

var allowedMIMETypes = map[string]struct{}{
	"image/jpeg":    {},
	"image/png":     {},
	"image/webp":    {},
	"image/gif":     {},
	"image/heic":    {},
	"image/heif":    {},
	"image/svg+xml": {},
}

// Result contains a normalized upload result ready for classification.
type Result struct {
	SourceMIME string
	PNGData    []byte
	Width      int
	Height     int
}

// Processor handles file parsing, validation and normalization into PNG.
type Processor struct {
	maxUploadBytes int64
	maxImageWidth  int
	maxImageHeight int
	maxImagePixels int64
}

// NewProcessor creates a new upload processor.
func NewProcessor(maxUploadMB, maxImageWidth, maxImageHeight, maxImagePixels int) *Processor {
	return &Processor{
		maxUploadBytes: int64(maxUploadMB) * 1024 * 1024,
		maxImageWidth:  maxImageWidth,
		maxImageHeight: maxImageHeight,
		maxImagePixels: int64(maxImagePixels),
	}
}

// Process parses and validates request upload and converts it into PNG.
func (p *Processor) Process(r *http.Request) (*Result, error) {
	payload, err := p.readSingleImagePart(r)
	if err != nil {
		return nil, err
	}

	mimeType, err := detectMIMEType(payload.filename, payload.headerContentType, payload.rawBytes)
	if err != nil {
		return nil, err
	}

	if mimeType != "image/svg+xml" {
		cfg, cfgErr := decodeImageConfig(mimeType, payload.rawBytes)
		if cfgErr != nil {
			return nil, newRequestError(http.StatusUnprocessableEntity, apierr.CodeInvalidImage, "Uploaded image cannot be decoded.")
		}

		if limitErr := validateImageDimensions(cfg.Width, cfg.Height, p.maxImageWidth, p.maxImageHeight, p.maxImagePixels); limitErr != nil {
			return nil, mapDimensionLimitError(limitErr)
		}
	}

	img, err := decodeImage(mimeType, payload.rawBytes, p.maxImageWidth, p.maxImageHeight, p.maxImagePixels)
	if err != nil {
		if errors.Is(err, errImageDimensionsExceeded) {
			return nil, mapDimensionLimitError(err)
		}
		return nil, newRequestError(http.StatusUnprocessableEntity, apierr.CodeInvalidImage, "Uploaded image cannot be decoded.")
	}

	bounds := img.Bounds()
	if err := validateImageDimensions(bounds.Dx(), bounds.Dy(), p.maxImageWidth, p.maxImageHeight, p.maxImagePixels); err != nil {
		return nil, mapDimensionLimitError(err)
	}

	pngBytes, err := encodePNG(img)
	if err != nil {
		return nil, fmt.Errorf("failed to encode normalized PNG: %w", err)
	}

	return &Result{
		SourceMIME: mimeType,
		PNGData:    pngBytes,
		Width:      bounds.Dx(),
		Height:     bounds.Dy(),
	}, nil
}

type filePayload struct {
	filename          string
	headerContentType string
	rawBytes          []byte
}

func (p *Processor) readSingleImagePart(r *http.Request) (*filePayload, error) {
	contentType := strings.TrimSpace(r.Header.Get("Content-Type"))
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil || mediaType != "multipart/form-data" {
		return nil, newRequestError(http.StatusBadRequest, apierr.CodeBadRequest, "Request must be multipart/form-data.")
	}

	reader, err := r.MultipartReader()
	if err != nil {
		if isMaxBytesError(err) {
			return nil, newRequestError(http.StatusRequestEntityTooLarge, apierr.CodeFileTooLarge, "Uploaded file exceeds maximum allowed size.")
		}
		return nil, newRequestError(http.StatusBadRequest, apierr.CodeBadRequest, "Request body is not a valid multipart form.")
	}

	fileCount := 0
	var payload *filePayload

	for {
		part, nextErr := reader.NextPart()
		if nextErr == io.EOF {
			break
		}
		if nextErr != nil {
			if isMaxBytesError(nextErr) {
				return nil, newRequestError(http.StatusRequestEntityTooLarge, apierr.CodeFileTooLarge, "Uploaded file exceeds maximum allowed size.")
			}
			return nil, newRequestError(http.StatusBadRequest, apierr.CodeBadRequest, "Failed to read multipart form.")
		}

		if part.FileName() == "" {
			_ = part.Close()
			continue
		}

		fileCount++
		if part.FormName() != formFieldName {
			_ = part.Close()
			return nil, newRequestError(http.StatusBadRequest, apierr.CodeBadRequest, "File field must be named image.")
		}
		if fileCount > 1 {
			_ = part.Close()
			return nil, newRequestError(http.StatusBadRequest, apierr.CodeBadRequest, "Only one image file is allowed.")
		}

		rawBytes, readErr := readLimited(part, p.maxUploadBytes+1)
		_ = part.Close()
		if readErr != nil {
			if isMaxBytesError(readErr) {
				return nil, newRequestError(http.StatusRequestEntityTooLarge, apierr.CodeFileTooLarge, "Uploaded file exceeds maximum allowed size.")
			}
			return nil, fmt.Errorf("failed to read uploaded file: %w", readErr)
		}
		if len(rawBytes) == 0 {
			return nil, newRequestError(http.StatusBadRequest, apierr.CodeBadRequest, "Uploaded file is empty.")
		}
		if int64(len(rawBytes)) > p.maxUploadBytes {
			return nil, newRequestError(http.StatusRequestEntityTooLarge, apierr.CodeFileTooLarge, "Uploaded file exceeds maximum allowed size.")
		}

		payload = &filePayload{
			filename:          part.FileName(),
			headerContentType: part.Header.Get("Content-Type"),
			rawBytes:          rawBytes,
		}
	}

	if payload == nil {
		return nil, newRequestError(http.StatusBadRequest, apierr.CodeMissingImage, "Missing file field image.")
	}

	return payload, nil
}

func readLimited(reader io.Reader, limit int64) ([]byte, error) {
	return io.ReadAll(io.LimitReader(reader, limit))
}

func isMaxBytesError(err error) bool {
	var maxBytesErr *http.MaxBytesError
	return errors.As(err, &maxBytesErr)
}

func detectMIMEType(filename, headerContentType string, rawBytes []byte) (string, error) {
	for _, candidate := range []string{
		normalizeMIME(headerContentType),
		http.DetectContentType(first512(rawBytes)),
		mimeByExtension(filename),
		svgMIMEFromContent(rawBytes),
	} {
		if isAllowedMIME(candidate) {
			return candidate, nil
		}
	}

	return "", newRequestError(http.StatusUnsupportedMediaType, apierr.CodeUnsupportedMedia, "Uploaded file is not a supported image type.")
}

func mapDimensionLimitError(err error) *RequestError {
	message := "Uploaded image dimensions exceed maximum allowed limits."
	if !errors.Is(err, errImageDimensionsExceeded) {
		message = "Uploaded image has invalid dimensions."
	}

	return newRequestError(http.StatusUnprocessableEntity, apierr.CodeInvalidImage, message)
}

func normalizeMIME(value string) string {
	if strings.TrimSpace(value) == "" {
		return ""
	}

	mediaType, _, err := mime.ParseMediaType(value)
	if err != nil {
		return strings.ToLower(strings.TrimSpace(value))
	}
	return strings.ToLower(strings.TrimSpace(mediaType))
}

func first512(raw []byte) []byte {
	if len(raw) < 512 {
		return raw
	}
	return raw[:512]
}

func mimeByExtension(filename string) string {
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".webp":
		return "image/webp"
	case ".gif":
		return "image/gif"
	case ".heic":
		return "image/heic"
	case ".heif":
		return "image/heif"
	case ".svg":
		return "image/svg+xml"
	default:
		return ""
	}
}

func svgMIMEFromContent(rawBytes []byte) string {
	text := strings.TrimSpace(strings.ToLower(string(first512(rawBytes))))
	if strings.Contains(text, "<svg") {
		return "image/svg+xml"
	}
	return ""
}

func isAllowedMIME(mimeType string) bool {
	_, exists := allowedMIMETypes[mimeType]
	return exists
}

func decodeImageConfig(mimeType string, rawBytes []byte) (image.Config, error) {
	reader := bytes.NewReader(rawBytes)

	switch mimeType {
	case "image/jpeg":
		return jpeg.DecodeConfig(reader)
	case "image/png":
		return png.DecodeConfig(reader)
	case "image/webp":
		return webp.DecodeConfig(reader)
	case "image/gif":
		return gif.DecodeConfig(reader)
	case "image/heic", "image/heif":
		return heic.DecodeConfig(reader)
	default:
		return image.Config{}, fmt.Errorf("unsupported mime type for decode config: %s", mimeType)
	}
}

func decodeImage(mimeType string, rawBytes []byte, maxImageWidth, maxImageHeight int, maxImagePixels int64) (image.Image, error) {
	reader := bytes.NewReader(rawBytes)

	switch mimeType {
	case "image/jpeg":
		return jpeg.Decode(reader)
	case "image/png":
		return png.Decode(reader)
	case "image/webp":
		return webp.Decode(reader)
	case "image/gif":
		// gif.Decode decodes the first frame only, matching the specification.
		return gif.Decode(reader)
	case "image/heic", "image/heif":
		return heic.Decode(reader)
	case "image/svg+xml":
		return rasterizeSVG(rawBytes, maxImageWidth, maxImageHeight, maxImagePixels)
	default:
		return nil, fmt.Errorf("unsupported mime type: %s", mimeType)
	}
}

func validateImageDimensions(width, height, maxImageWidth, maxImageHeight int, maxImagePixels int64) error {
	if width <= 0 || height <= 0 {
		return fmt.Errorf("%w: non-positive dimensions", errImageDimensionsExceeded)
	}
	if width > maxImageWidth {
		return fmt.Errorf("%w: width exceeds max limit", errImageDimensionsExceeded)
	}
	if height > maxImageHeight {
		return fmt.Errorf("%w: height exceeds max limit", errImageDimensionsExceeded)
	}

	pixels := int64(width) * int64(height)
	if pixels/int64(width) != int64(height) {
		return fmt.Errorf("%w: pixel count overflow", errImageDimensionsExceeded)
	}
	if pixels > maxImagePixels {
		return fmt.Errorf("%w: pixel count exceeds max limit", errImageDimensionsExceeded)
	}

	return nil
}

func encodePNG(img image.Image) ([]byte, error) {
	var buffer bytes.Buffer
	encoder := png.Encoder{CompressionLevel: png.DefaultCompression}
	if err := encoder.Encode(&buffer, img); err != nil {
		return nil, err
	}

	return buffer.Bytes(), nil
}
