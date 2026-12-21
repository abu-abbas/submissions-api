package unit_test

import (
	"fmt"
	"net/http"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/support/apierror"
)

func TestErrorCodes(t *testing.T) {
	cases := []struct {
		err  error
		code string
	}{
		{apierror.ErrInvalidCredentials, apierror.CodeInvalidCredentials},
		{fmt.Errorf("context: %w", apierror.ErrSubmissionLocked), apierror.CodeSubmissionLocked},
		{apierror.InvalidTransition("draft", "approved"), apierror.CodeInvalidTransition},
		{&db.NotFoundError{Table: "pengajuans"}, apierror.CodeNotFound},
		{&web.InputError{}, apierror.CodeValidationFailed},
		{&web.Error{Status: http.StatusForbidden}, apierror.CodeForbidden},
		{&web.Error{Status: http.StatusTooManyRequests}, apierror.CodeTooManyRequests},
		{&web.Error{Status: http.StatusRequestEntityTooLarge}, apierror.CodePayloadTooLarge},
		{fmt.Errorf("boom"), apierror.CodeServerError},
	}

	for _, c := range cases {
		if got := apierror.CodeOf(c.err); got != c.code {
			t.Errorf("CodeOf(%v) = %q, want %q", c.err, got, c.code)
		}
	}
}

func TestDomainErrorsCarryTheirStatus(t *testing.T) {
	if got := web.StatusOf(apierror.ErrSubmissionLocked); got != http.StatusConflict {
		t.Errorf("locked status = %d", got)
	}
	if got := web.StatusOf(apierror.ErrInvalidCredentials); got != http.StatusUnauthorized {
		t.Errorf("credentials status = %d", got)
	}
}
