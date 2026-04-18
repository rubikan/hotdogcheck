package upload

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"image"
	"io"
	"math"
	"strconv"
	"strings"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
)

func rasterizeSVG(rawBytes []byte, maxImageWidth, maxImageHeight int, maxImagePixels int64) (image.Image, error) {
	if err := sanitizeSVG(rawBytes); err != nil {
		return nil, err
	}

	icon, err := oksvg.ReadIconStream(bytes.NewReader(rawBytes), oksvg.WarnErrorMode)
	if err != nil {
		return nil, err
	}

	width, height, err := svgDimensions(rawBytes, icon)
	if err != nil {
		return nil, err
	}
	if err := validateImageDimensions(width, height, maxImageWidth, maxImageHeight, maxImagePixels); err != nil {
		return nil, err
	}

	icon.SetTarget(0, 0, float64(width), float64(height))

	dst := image.NewRGBA(image.Rect(0, 0, width, height))
	scanner := rasterx.NewScannerGV(width, height, dst, dst.Bounds())
	raster := rasterx.NewDasher(width, height, scanner)
	icon.Draw(raster, 1.0)

	return dst, nil
}

func sanitizeSVG(rawBytes []byte) error {
	decoder := xml.NewDecoder(bytes.NewReader(rawBytes))
	foundSVG := false

	for {
		token, err := decoder.Token()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return err
		}

		startElement, ok := token.(xml.StartElement)
		if !ok {
			continue
		}

		tagName := strings.ToLower(startElement.Name.Local)
		if tagName == "svg" {
			foundSVG = true
		}
		if isBlockedSVGElement(tagName) {
			return fmt.Errorf("blocked SVG element: %s", tagName)
		}

		for _, attr := range startElement.Attr {
			attrName := strings.ToLower(attr.Name.Local)
			attrValue := strings.TrimSpace(strings.ToLower(attr.Value))

			if strings.HasPrefix(attrName, "on") {
				return fmt.Errorf("inline SVG event handlers are not allowed")
			}
			if strings.Contains(attrValue, "javascript:") {
				return fmt.Errorf("javascript references are not allowed in SVG")
			}
			if attrName == "style" && containsExternalStyleReference(attrValue) {
				return fmt.Errorf("external style references are not allowed in SVG")
			}
			if isReferenceAttribute(attrName) && isExternalReference(attrValue) {
				return fmt.Errorf("external SVG references are not allowed")
			}
		}
	}

	if !foundSVG {
		return fmt.Errorf("invalid svg document")
	}

	return nil
}

func isBlockedSVGElement(tagName string) bool {
	switch tagName {
	case "script", "iframe", "object", "embed", "foreignobject":
		return true
	default:
		return false
	}
}

func isReferenceAttribute(attrName string) bool {
	switch attrName {
	case "href", "src":
		return true
	default:
		return false
	}
}

func isExternalReference(value string) bool {
	switch {
	case strings.HasPrefix(value, "http://"):
		return true
	case strings.HasPrefix(value, "https://"):
		return true
	case strings.HasPrefix(value, "file://"):
		return true
	case strings.HasPrefix(value, "ftp://"):
		return true
	case strings.HasPrefix(value, "//"):
		return true
	default:
		return false
	}
}

func containsExternalStyleReference(style string) bool {
	if strings.Contains(style, "url(http://") {
		return true
	}
	if strings.Contains(style, "url(https://") {
		return true
	}
	if strings.Contains(style, "url(//") {
		return true
	}
	if strings.Contains(style, "@import") {
		return true
	}

	return false
}

func svgDimensions(rawBytes []byte, icon *oksvg.SvgIcon) (int, int, error) {
	width, height, err := parseSVGRootSize(rawBytes)
	if err == nil && width > 0 && height > 0 {
		return width, height, nil
	}

	viewBoxWidth := int(math.Round(icon.ViewBox.W))
	viewBoxHeight := int(math.Round(icon.ViewBox.H))
	if viewBoxWidth > 0 && viewBoxHeight > 0 {
		return viewBoxWidth, viewBoxHeight, nil
	}

	return 0, 0, fmt.Errorf("unable to determine svg dimensions")
}

func parseSVGRootSize(rawBytes []byte) (int, int, error) {
	decoder := xml.NewDecoder(bytes.NewReader(rawBytes))

	for {
		token, err := decoder.Token()
		if err != nil {
			return 0, 0, err
		}

		startElement, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		if strings.ToLower(startElement.Name.Local) != "svg" {
			continue
		}

		var widthValue string
		var heightValue string
		for _, attr := range startElement.Attr {
			name := strings.ToLower(attr.Name.Local)
			switch name {
			case "width":
				widthValue = attr.Value
			case "height":
				heightValue = attr.Value
			}
		}

		if strings.TrimSpace(widthValue) == "" || strings.TrimSpace(heightValue) == "" {
			return 0, 0, fmt.Errorf("svg width/height attributes are not present")
		}

		width, err := parseSVGLength(widthValue)
		if err != nil {
			return 0, 0, err
		}
		height, err := parseSVGLength(heightValue)
		if err != nil {
			return 0, 0, err
		}

		return width, height, nil
	}
}

func parseSVGLength(value string) (int, error) {
	normalized := strings.ToLower(strings.TrimSpace(value))
	normalized = strings.TrimSuffix(normalized, "px")

	floatValue, err := strconv.ParseFloat(normalized, 64)
	if err != nil {
		return 0, fmt.Errorf("unsupported svg length value: %s", value)
	}
	if floatValue <= 0 {
		return 0, fmt.Errorf("svg length must be positive")
	}

	return int(math.Round(floatValue)), nil
}
