package upload

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestProcessRejectsMissingImage(t *testing.T) {
	processor := NewProcessor(10)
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
	if requestErr.Code != "bad_request" {
		t.Fatalf("expected bad_request code, got %s", requestErr.Code)
	}
}

func TestProcessRejectsTooLargeFile(t *testing.T) {
	processor := NewProcessor(1)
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
	if requestErr.Code != "file_too_large" {
		t.Fatalf("expected file_too_large, got %s", requestErr.Code)
	}
}

func TestProcessRejectsUnsupportedMediaType(t *testing.T) {
	processor := NewProcessor(10)
	request := multipartRequest(t, "image", "file.txt", []byte("not an image"))

	_, err := processor.Process(request)
	if err == nil {
		t.Fatalf("expected unsupported media type error")
	}

	requestErr, ok := err.(*RequestError)
	if !ok {
		t.Fatalf("expected RequestError type")
	}
	if requestErr.Code != "unsupported_media_type" {
		t.Fatalf("expected unsupported_media_type, got %s", requestErr.Code)
	}
}

func TestProcessPNGSuccess(t *testing.T) {
	processor := NewProcessor(10)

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
	processor := NewProcessor(10)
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
	processor := NewProcessor(10)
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
	if requestErr.Code != "invalid_image" {
		t.Fatalf("expected invalid_image, got %s", requestErr.Code)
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
