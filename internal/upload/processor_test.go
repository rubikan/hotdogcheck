package upload

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"hotdogcheck/internal/apierr"
)

func TestProcessRejectsMissingImage(t *testing.T) {
	processor := NewProcessor(10, 8000, 8000, 40000000)
	request := httptest.NewRequest(http.MethodPost, "/api/classify", strings.NewReader(""))
	request.Header.Set("Content-Type", "multipart/form-data")

	_, err := processor.Process(request)
	if err == nil {
		t.Fatalf("expected missing image error")
	}

	requestErr, ok := err.(*RequestError)
	if !ok {
		t.Fatalf("expected RequestError type")
	}
	if requestErr.Code != apierr.CodeBadRequest {
		t.Fatalf("expected %s code, got %s", apierr.CodeBadRequest, requestErr.Code)
	}
}

func TestProcessRejectsTooLargeFile(t *testing.T) {
	processor := NewProcessor(1, 8000, 8000, 40000000)
	fileBytes := bytes.Repeat([]byte("a"), 2*1024*1024)
	request := multipartRequest(t, "image", "big.png", fileBytes)

	_, err := processor.Process(request)
	if err == nil {
		t.Fatalf("expected file too large error")
	}

	requestErr, ok := err.(*RequestError)
	if !ok {
		t.Fatalf("expected RequestError type")
	}
	if requestErr.Code != apierr.CodeFileTooLarge {
		t.Fatalf("expected %s, got %s", apierr.CodeFileTooLarge, requestErr.Code)
	}
}

func TestProcessRejectsUnsupportedMediaType(t *testing.T) {
	processor := NewProcessor(10, 8000, 8000, 40000000)
	request := multipartRequest(t, "image", "file.txt", []byte("not an image"))

	_, err := processor.Process(request)
	if err == nil {
		t.Fatalf("expected unsupported media type error")
	}

	requestErr, ok := err.(*RequestError)
	if !ok {
		t.Fatalf("expected RequestError type")
	}
	if requestErr.Code != apierr.CodeUnsupportedMedia {
		t.Fatalf("expected %s, got %s", apierr.CodeUnsupportedMedia, requestErr.Code)
	}
}

func TestProcessPNGSuccess(t *testing.T) {
	processor := NewProcessor(10, 8000, 8000, 40000000)

	sourceImage := image.NewRGBA(image.Rect(0, 0, 2, 1))
	sourceImage.Set(0, 0, color.RGBA{R: 255, G: 0, B: 0, A: 255})
	sourceImage.Set(1, 0, color.RGBA{R: 0, G: 0, B: 255, A: 255})

	var pngBytes bytes.Buffer
	if err := png.Encode(&pngBytes, sourceImage); err != nil {
		t.Fatalf("failed to encode test png: %v", err)
	}

	request := multipartRequest(t, "image", "sample.png", pngBytes.Bytes())
	result, err := processor.Process(request)
	if err != nil {
		t.Fatalf("expected success, got error: %v", err)
	}

	if result.SourceMIME != "image/png" {
		t.Fatalf("expected source mime image/png, got %s", result.SourceMIME)
	}
	if result.Width != 2 || result.Height != 1 {
		t.Fatalf("unexpected dimensions: %dx%d", result.Width, result.Height)
	}
	if len(result.PNGData) == 0 {
		t.Fatalf("expected non-empty normalized png data")
	}
}

func TestProcessGIFUsesFirstFrame(t *testing.T) {
	processor := NewProcessor(10, 8000, 8000, 40000000)
	gifBytes := buildTwoFrameGIF(t)

	request := multipartRequest(t, "image", "animated.gif", gifBytes)
	result, err := processor.Process(request)
	if err != nil {
		t.Fatalf("expected success, got error: %v", err)
	}

	img, err := png.Decode(bytes.NewReader(result.PNGData))
	if err != nil {
		t.Fatalf("failed to decode normalized png output: %v", err)
	}

	r, g, b, _ := img.At(0, 0).RGBA()
	if uint8(r>>8) != 255 || uint8(g>>8) != 0 || uint8(b>>8) != 0 {
		t.Fatalf("expected first frame red pixel, got r=%d g=%d b=%d", uint8(r>>8), uint8(g>>8), uint8(b>>8))
	}
}

func TestProcessRejectsUnsafeSVG(t *testing.T) {
	processor := NewProcessor(10, 8000, 8000, 40000000)
	unsafeSVG := []byte(`<svg width="64" height="64"><script>alert(1)</script></svg>`)
	request := multipartRequest(t, "image", "unsafe.svg", unsafeSVG)

	_, err := processor.Process(request)
	if err == nil {
		t.Fatalf("expected unsafe svg to fail")
	}

	requestErr, ok := err.(*RequestError)
	if !ok {
		t.Fatalf("expected RequestError type")
	}
	if requestErr.Code != apierr.CodeInvalidImage {
		t.Fatalf("expected %s, got %s", apierr.CodeInvalidImage, requestErr.Code)
	}
}

func TestIsMaxBytesError(t *testing.T) {
	if !isMaxBytesError(&http.MaxBytesError{Limit: 123}) {
		t.Fatalf("expected max bytes error to be recognized")
	}

	if !isMaxBytesError(fmt.Errorf("wrapped: %w", &http.MaxBytesError{Limit: 42})) {
		t.Fatalf("wrapped max bytes errors should be recognized")
	}

	if isMaxBytesError(errors.New("random")) {
		t.Fatalf("random errors must not be recognized as max bytes errors")
	}
}

func TestProcessRejectsImageOverConfiguredPixelLimit(t *testing.T) {
	processor := NewProcessor(10, 8000, 8000, 3)

	sourceImage := image.NewRGBA(image.Rect(0, 0, 2, 2))
	var pngBytes bytes.Buffer
	if err := png.Encode(&pngBytes, sourceImage); err != nil {
		t.Fatalf("failed to encode test png: %v", err)
	}

	request := multipartRequest(t, "image", "sample.png", pngBytes.Bytes())
	_, err := processor.Process(request)
	if err == nil {
		t.Fatalf("expected oversized pixel count image to fail")
	}

	requestErr, ok := err.(*RequestError)
	if !ok {
		t.Fatalf("expected RequestError type")
	}
	if requestErr.Code != apierr.CodeInvalidImage {
		t.Fatalf("expected %s, got %s", apierr.CodeInvalidImage, requestErr.Code)
	}
}

func TestProcessRejectsImageOverConfiguredDimensionLimit(t *testing.T) {
	processor := NewProcessor(10, 1, 8000, 40000000)

	sourceImage := image.NewRGBA(image.Rect(0, 0, 2, 1))
	var pngBytes bytes.Buffer
	if err := png.Encode(&pngBytes, sourceImage); err != nil {
		t.Fatalf("failed to encode test png: %v", err)
	}

	request := multipartRequest(t, "image", "sample.png", pngBytes.Bytes())
	_, err := processor.Process(request)
	if err == nil {
		t.Fatalf("expected oversized width image to fail")
	}

	requestErr, ok := err.(*RequestError)
	if !ok {
		t.Fatalf("expected RequestError type")
	}
	if requestErr.Code != apierr.CodeInvalidImage {
		t.Fatalf("expected %s, got %s", apierr.CodeInvalidImage, requestErr.Code)
	}
}

func TestProcessRejectsSVGOverConfiguredDimensionLimit(t *testing.T) {
	processor := NewProcessor(10, 1000, 1000, 40000000)
	oversizedSVG := []byte(`<svg width="1200" height="10"><rect width="1200" height="10" fill="#00ff00"/></svg>`)
	request := multipartRequest(t, "image", "oversized.svg", oversizedSVG)

	_, err := processor.Process(request)
	if err == nil {
		t.Fatalf("expected oversized svg to fail")
	}

	requestErr, ok := err.(*RequestError)
	if !ok {
		t.Fatalf("expected RequestError type")
	}
	if requestErr.Code != apierr.CodeInvalidImage {
		t.Fatalf("expected %s, got %s", apierr.CodeInvalidImage, requestErr.Code)
	}
}

func multipartRequest(t *testing.T, fieldName, fileName string, payload []byte) *http.Request {
	t.Helper()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	part, err := writer.CreateFormFile(fieldName, fileName)
	if err != nil {
		t.Fatalf("failed to create multipart file part: %v", err)
	}
	if _, err := part.Write(payload); err != nil {
		t.Fatalf("failed to write multipart payload: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("failed to close multipart writer: %v", err)
	}

	request := httptest.NewRequest(http.MethodPost, "/api/classify", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())

	return request
}

func buildTwoFrameGIF(t *testing.T) []byte {
	t.Helper()

	firstFrame := image.NewPaletted(image.Rect(0, 0, 1, 1), color.Palette{
		color.RGBA{0, 0, 0, 255},
		color.RGBA{255, 0, 0, 255},
		color.RGBA{0, 0, 255, 255},
	})
	firstFrame.Pix[0] = 1

	secondFrame := image.NewPaletted(image.Rect(0, 0, 1, 1), firstFrame.Palette)
	secondFrame.Pix[0] = 2

	animated := &gif.GIF{
		Image: []*image.Paletted{firstFrame, secondFrame},
		Delay: []int{1, 1},
	}

	var buffer bytes.Buffer
	if err := gif.EncodeAll(&buffer, animated); err != nil {
		t.Fatalf("failed to encode animated gif: %v", err)
	}

	return buffer.Bytes()
}
