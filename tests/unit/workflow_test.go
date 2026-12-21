package unit_test

import (
	"testing"

	"app/models"
)

func TestStatusTransitions(t *testing.T) {
	cases := []struct {
		from, to models.Status
		allowed  bool
	}{
		{models.StatusDraft, models.StatusSubmitted, true},
		{models.StatusDraft, models.StatusApproved, false},
		{models.StatusDraft, models.StatusRejected, false},
		{models.StatusSubmitted, models.StatusApproved, true},
		{models.StatusSubmitted, models.StatusRejected, true},
		{models.StatusSubmitted, models.StatusDraft, false},
		{models.StatusRejected, models.StatusDraft, true},
		{models.StatusRejected, models.StatusApproved, false},
		{models.StatusApproved, models.StatusDraft, false},
		{models.StatusApproved, models.StatusRejected, false},
	}

	for _, c := range cases {
		if got := c.from.CanTransitionTo(c.to); got != c.allowed {
			t.Errorf("%s -> %s: got %v, want %v", c.from, c.to, got, c.allowed)
		}
	}
}

func TestOnlyDraftsAreEditable(t *testing.T) {
	for _, status := range models.Statuses {
		if got, want := status.IsEditable(), status == models.StatusDraft; got != want {
			t.Errorf("%s editable: got %v, want %v", status, got, want)
		}
	}
}

func TestOnlyApprovalAndRejectionAreReviews(t *testing.T) {
	for _, status := range models.Statuses {
		want := status == models.StatusApproved || status == models.StatusRejected
		if got := status.IsReview(); got != want {
			t.Errorf("%s review: got %v, want %v", status, got, want)
		}
	}
}
