package openai

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"strings"
	"time"

	"hotdogcheck/internal/apierr"
)

const (
	responsesEndpoint   = apiBaseURL + "/v1/responses"
	initialRetryBackoff = 300 * time.Millisecond
)

// Classification contains a validated binary classification output.
type Classification struct {
	Result string
	Model  string
}

// ClassifyError is an API-safe classification error.
type ClassifyError struct {
	Status    int
	Code      string
	Message   string
	retryable bool
	Err       error
}

func (e *ClassifyError) Error() string {
	if e.Err == nil {
		return e.Message
	}
	return fmt.Sprintf("%s: %v", e.Message, e.Err)
}

// Retryable indicates whether a classify request can be retried.
func (e *ClassifyError) Retryable() bool {
	return e.retryable
}

func newClassifyError(status int, code, message string, retryable bool, err error) *ClassifyError {
	return &ClassifyError{
		Status:    status,
		Code:      code,
		Message:   message,
		retryable: retryable,
		Err:       err,
	}
}

// Classifier uses OpenAI Responses API for hotdog binary classification.
type Classifier struct {
	apiKey          string
	model           string
	maxOutputTokens int
	client          *http.Client
}

// NewClassifier creates a new OpenAI classifier client.
func NewClassifier(apiKey, model string, timeoutSeconds, maxOutputTokens int) *Classifier {
	return &Classifier{
		apiKey:          apiKey,
		model:           model,
		maxOutputTokens: maxOutputTokens,
		client: &http.Client{
			Timeout: time.Duration(timeoutSeconds) * time.Second,
		},
	}
}

// Classify sends a normalized PNG image to OpenAI and returns hotdog/not_hotdog.
func (c *Classifier) Classify(ctx context.Context, pngData []byte) (*Classification, error) {
	backoff := initialRetryBackoff

	for attempt := 0; attempt < 2; attempt++ {
		result, err := c.classifyOnce(ctx, pngData)
		if err == nil {
			return result, nil
		}

		var classifyErr *ClassifyError
		if !errors.As(err, &classifyErr) || !classifyErr.Retryable() || attempt == 1 {
			return nil, err
		}

		if sleepErr := sleepWithContext(ctx, backoff+jitterDuration(100*time.Millisecond)); sleepErr != nil {
			return nil, newClassifyError(http.StatusGatewayTimeout, apierr.CodeUpstreamTimeout, "OpenAI request timed out.", false, sleepErr)
		}
		backoff *= 2
	}

	return nil, newClassifyError(http.StatusBadGateway, apierr.CodeUpstreamError, "Failed to classify image with OpenAI.", false, nil)
}

func (c *Classifier) classifyOnce(ctx context.Context, pngData []byte) (*Classification, error) {
	requestBody, err := c.buildRequestBody(pngData)
	if err != nil {
		return nil, newClassifyError(http.StatusBadGateway, apierr.CodeUpstreamError, "Failed to prepare OpenAI request.", false, err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, responsesEndpoint, bytes.NewReader(requestBody))
	if err != nil {
		return nil, newClassifyError(http.StatusBadGateway, apierr.CodeUpstreamError, "Failed to prepare OpenAI request.", false, err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return nil, newClassifyError(http.StatusGatewayTimeout, apierr.CodeUpstreamTimeout, "OpenAI request timed out.", true, err)
		}
		return nil, newClassifyError(http.StatusBadGateway, apierr.CodeUpstreamError, "OpenAI request failed.", true, err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, newClassifyError(http.StatusBadGateway, apierr.CodeUpstreamError, "Failed to read OpenAI response.", false, err)
	}

	if resp.StatusCode == http.StatusTooManyRequests {
		return nil, newClassifyError(http.StatusTooManyRequests, apierr.CodeUpstreamRateLimited, parseOpenAIErrorMessage(bodyBytes, "OpenAI rate limit reached."), true, nil)
	}
	if resp.StatusCode >= http.StatusInternalServerError {
		return nil, newClassifyError(http.StatusBadGateway, apierr.CodeUpstreamError, parseOpenAIErrorMessage(bodyBytes, "OpenAI service error."), true, nil)
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, newClassifyError(http.StatusBadGateway, apierr.CodeUpstreamError, parseOpenAIErrorMessage(bodyBytes, "OpenAI request failed."), false, nil)
	}

	var apiResponse responsesCreateResponse
	if err := json.Unmarshal(bodyBytes, &apiResponse); err != nil {
		return nil, newClassifyError(http.StatusBadGateway, apierr.CodeUpstreamError, "Failed to parse OpenAI response JSON.", false, err)
	}

	jsonPayload := extractOutputText(apiResponse)
	if strings.TrimSpace(jsonPayload) == "" {
		return nil, newClassifyError(http.StatusBadGateway, apierr.CodeUpstreamError, "OpenAI returned an empty output.", false, nil)
	}

	normalizedPayload := normalizePotentialJSONFence(jsonPayload)
	var output structuredClassificationOutput
	if err := json.Unmarshal([]byte(normalizedPayload), &output); err != nil {
		return nil, newClassifyError(http.StatusBadGateway, apierr.CodeUpstreamError, "OpenAI returned non-parseable classification output.", false, err)
	}

	classification := strings.ToLower(strings.TrimSpace(output.Result))
	if classification != "hotdog" && classification != "not_hotdog" {
		return nil, newClassifyError(http.StatusBadGateway, apierr.CodeUpstreamError, "OpenAI returned an unsupported classification value.", false, nil)
	}

	modelName := strings.TrimSpace(apiResponse.Model)
	if modelName == "" {
		modelName = c.model
	}

	return &Classification{
		Result: classification,
		Model:  modelName,
	}, nil
}

func (c *Classifier) buildRequestBody(pngData []byte) ([]byte, error) {
	base64Image := base64.StdEncoding.EncodeToString(pngData)
	imageDataURL := "data:image/png;base64," + base64Image

	requestPayload := responsesCreateRequest{
		Model: c.model,
		Input: []responsesInputMessage{
			{
				Role: "user",
				Content: []responsesInputContent{
					{
						Type: "input_text",
						Text: classificationPrompt,
					},
					{
						Type:     "input_image",
						ImageURL: imageDataURL,
						Detail:   "high",
					},
				},
			},
		},
		Text: responsesTextSettings{
			Format: responsesTextFormat{
				Type:   "json_schema",
				Name:   "hotdog_classification",
				Strict: true,
				Schema: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"result": map[string]any{
							"type": "string",
							"enum": []string{"hotdog", "not_hotdog"},
						},
					},
					"required":             []string{"result"},
					"additionalProperties": false,
				},
			},
		},
		Temperature:     0,
		MaxOutputTokens: c.maxOutputTokens,
	}

	body, err := json.Marshal(requestPayload)
	if err != nil {
		return nil, err
	}

	return body, nil
}

func parseOpenAIErrorMessage(body []byte, fallback string) string {
	var payload struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}

	if err := json.Unmarshal(body, &payload); err != nil {
		return fallback
	}

	msg := strings.TrimSpace(payload.Error.Message)
	if msg == "" {
		return fallback
	}

	return msg
}

func extractOutputText(apiResponse responsesCreateResponse) string {
	if text := strings.TrimSpace(apiResponse.OutputText); text != "" {
		return text
	}

	var builder strings.Builder
	for _, outputItem := range apiResponse.Output {
		for _, contentItem := range outputItem.Content {
			candidate := strings.TrimSpace(contentItem.Text)
			if candidate == "" {
				candidate = strings.TrimSpace(contentItem.OutputText)
			}
			if candidate == "" {
				continue
			}

			if builder.Len() > 0 {
				builder.WriteString("\n")
			}
			builder.WriteString(candidate)
		}
	}

	return builder.String()
}

func normalizePotentialJSONFence(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if !strings.HasPrefix(trimmed, "```") {
		return trimmed
	}

	trimmed = strings.TrimPrefix(trimmed, "```json")
	trimmed = strings.TrimPrefix(trimmed, "```")
	trimmed = strings.TrimSuffix(trimmed, "```")
	return strings.TrimSpace(trimmed)
}

func sleepWithContext(ctx context.Context, duration time.Duration) error {
	timer := time.NewTimer(duration)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func jitterDuration(max time.Duration) time.Duration {
	if max <= 0 {
		return 0
	}

	return time.Duration(rand.IntN(int(max.Milliseconds())+1)) * time.Millisecond
}

const classificationPrompt = `You are a strict binary image classifier.

Classify the provided image as exactly one of:
- "hotdog"
- "not_hotdog"

Classification policy:
- Any image that shows a hotdog in any form MUST be "hotdog".
- This includes real photos, cartoons, partial hotdogs, and packaging depictions.
- If no hotdog is present, return "not_hotdog".

Return only JSON that matches the required schema.`

type responsesCreateRequest struct {
	Model           string                  `json:"model"`
	Input           []responsesInputMessage `json:"input"`
	Text            responsesTextSettings   `json:"text"`
	Temperature     float64                 `json:"temperature"`
	MaxOutputTokens int                     `json:"max_output_tokens"`
}

type responsesInputMessage struct {
	Role    string                  `json:"role"`
	Content []responsesInputContent `json:"content"`
}

type responsesInputContent struct {
	Type     string `json:"type"`
	Text     string `json:"text,omitempty"`
	ImageURL string `json:"image_url,omitempty"`
	Detail   string `json:"detail,omitempty"`
}

type responsesTextSettings struct {
	Format responsesTextFormat `json:"format"`
}

type responsesTextFormat struct {
	Type   string         `json:"type"`
	Name   string         `json:"name"`
	Strict bool           `json:"strict"`
	Schema map[string]any `json:"schema"`
}

type responsesCreateResponse struct {
	Model      string                `json:"model"`
	OutputText string                `json:"output_text"`
	Output     []responsesOutputItem `json:"output"`
}

type responsesOutputItem struct {
	Content []responsesOutputContent `json:"content"`
}

type responsesOutputContent struct {
	Type       string `json:"type"`
	Text       string `json:"text"`
	OutputText string `json:"output_text"`
}

type structuredClassificationOutput struct {
	Result string `json:"result"`
}
