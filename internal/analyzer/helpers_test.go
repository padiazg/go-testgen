package analyzer

import (
	"errors"
	"strings"
	"testing"
)

func TestTooNewVersionHint(t *testing.T) {
	const hintMarker = "go install github.com/padiazg/go-testgen@latest"

	tests := []struct {
		name   string
		err    error
		hinted bool
	}{
		{
			name:   "go/types too-new error gets the hint",
			err:    errors.New("package error: /x/y.go:1:1: package requires newer Go version go1.27 (application built with go1.26)"),
			hinted: true,
		},
		{
			name:   "unrelated error passes through untouched",
			err:    errors.New("no Go files found"),
			hinted: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tooNewVersionHint(tt.err)
			if strings.Contains(got.Error(), hintMarker) != tt.hinted {
				t.Fatalf("tooNewVersionHint() = %q, wanted hinted=%v", got, tt.hinted)
			}
			if !strings.Contains(got.Error(), tt.err.Error()) {
				t.Fatalf("original error message lost: %q", got)
			}
		})
	}
}
