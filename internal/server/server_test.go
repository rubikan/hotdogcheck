package server

import "testing"

func TestClassifyBodyLimitBytes(t *testing.T) {
	cases := []struct {
		name        string
		uploadMB    int
		expectedMin int64
	}{
		{name: "one_mb", uploadMB: 1, expectedMin: 2 * 1024 * 1024},
		{name: "ten_mb", uploadMB: 10, expectedMin: 11 * 1024 * 1024},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := classifyBodyLimitBytes(tc.uploadMB)
			if got != tc.expectedMin {
				t.Fatalf("expected %d, got %d", tc.expectedMin, got)
			}
		})
	}
}
