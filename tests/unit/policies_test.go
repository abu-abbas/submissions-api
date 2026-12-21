package unit_test

import (
	"context"
	"testing"

	"app/models"
	"app/policies"
)

func TestPolicies(t *testing.T) {
	ctx := context.Background()
	owner := &models.User{ID: 1, Role: models.RoleUser}
	stranger := &models.User{ID: 2, Role: models.RoleUser}
	admin := &models.User{ID: 3, Role: models.RoleAdmin}
	submission := &models.Submission{ID: 10, UserID: owner.ID, Status: models.StatusSubmitted}

	cases := []struct {
		name    string
		err     error
		allowed bool
	}{
		{"owner views", policies.ViewSubmission(submission)(ctx, owner), true},
		{"stranger views", policies.ViewSubmission(submission)(ctx, stranger), false},
		{"admin views", policies.ViewSubmission(submission)(ctx, admin), true},
		{"owner updates", policies.UpdateSubmission(submission)(ctx, owner), true},
		{"stranger updates", policies.UpdateSubmission(submission)(ctx, stranger), false},
		{"owner deletes", policies.DeleteSubmission(submission)(ctx, owner), true},
		{"stranger deletes", policies.DeleteSubmission(submission)(ctx, stranger), false},
		{"admin deletes", policies.DeleteSubmission(submission)(ctx, admin), true},
		{"owner submits", policies.ChangeSubmissionStatus(submission, models.StatusSubmitted)(ctx, owner), true},
		{"owner approves", policies.ChangeSubmissionStatus(submission, models.StatusApproved)(ctx, owner), false},
		{"owner rejects", policies.ChangeSubmissionStatus(submission, models.StatusRejected)(ctx, owner), false},
		{"admin approves", policies.ChangeSubmissionStatus(submission, models.StatusApproved)(ctx, admin), true},
		{"stranger submits", policies.ChangeSubmissionStatus(submission, models.StatusSubmitted)(ctx, stranger), false},
	}

	for _, c := range cases {
		if (c.err == nil) != c.allowed {
			t.Errorf("%s: allowed = %v, want %v (%v)", c.name, c.err == nil, c.allowed, c.err)
		}
	}
}
