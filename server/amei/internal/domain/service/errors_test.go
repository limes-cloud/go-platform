package service

import (
	"errors"
	"testing"

	apierrors "github.com/limes-cloud/amei/api/errors"
)

func TestDBErrorOnlyPassesThroughPBErrors(t *testing.T) {
	raw := errors.New("database unavailable")
	if err := dbError(raw); !apierrors.IsInternalError(err) {
		t.Fatalf("raw db error = %v, want PB internal error", err)
	}

	apiErr := apierrors.ErrorNotFound("account")
	if err := dbError(apiErr); err != apiErr {
		t.Fatalf("PB error was replaced: %v", err)
	}
}
