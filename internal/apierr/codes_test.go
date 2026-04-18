package apierr

import "testing"

func TestIsAllowedCode(t *testing.T) {
	cases := []struct {
		name  string
		code  string
		valid bool
	}{
		{name: "bad_request", code: CodeBadRequest, valid: true},
		{name: "missing_image", code: CodeMissingImage, valid: true},
		{name: "file_too_large", code: CodeFileTooLarge, valid: true},
		{name: "unsupported_media_type", code: CodeUnsupportedMedia, valid: true},
		{name: "invalid_image", code: CodeInvalidImage, valid: true},
		{name: "rate_limited", code: CodeRateLimited, valid: true},
		{name: "upstream_rate_limited", code: CodeUpstreamRateLimited, valid: true},
		{name: "upstream_error", code: CodeUpstreamError, valid: true},
		{name: "upstream_timeout", code: CodeUpstreamTimeout, valid: true},
		{name: "internal_error", code: CodeInternalError, valid: true},
		{name: "invalid", code: "random_code", valid: false},
		{name: "empty", code: "", valid: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := IsAllowedCode(tc.code)
			if got != tc.valid {
				t.Fatalf("expected valid=%t, got %t for code=%q", tc.valid, got, tc.code)
			}
		})
	}
}
