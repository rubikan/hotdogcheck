package apierr

const (
	CodeBadRequest          = "bad_request"
	CodeMissingImage        = "missing_image"
	CodeFileTooLarge        = "file_too_large"
	CodeUnsupportedMedia    = "unsupported_media_type"
	CodeInvalidImage        = "invalid_image"
	CodeRateLimited         = "rate_limited"
	CodeUpstreamRateLimited = "upstream_rate_limited"
	CodeUpstreamError       = "upstream_error"
	CodeUpstreamTimeout     = "upstream_timeout"
	CodeInternalError       = "internal_error"
)

var allowedCodes = map[string]struct{}{
	CodeBadRequest:          {},
	CodeMissingImage:        {},
	CodeFileTooLarge:        {},
	CodeUnsupportedMedia:    {},
	CodeInvalidImage:        {},
	CodeRateLimited:         {},
	CodeUpstreamRateLimited: {},
	CodeUpstreamError:       {},
	CodeUpstreamTimeout:     {},
	CodeInternalError:       {},
}

// IsAllowedCode returns whether the given error code is part of the public API contract.
func IsAllowedCode(code string) bool {
	_, exists := allowedCodes[code]
	return exists
}
