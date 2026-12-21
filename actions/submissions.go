// Package actions berisi aturan bisnis workflow pengajuan, terpisah dari
// handler (HTTP) dan repository (penyimpanan).
package actions

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
	"app/policies"
	"app/repositories"
	"app/responses"
	"app/support/apierror"
)

// UpdateSubmission authorizes and applies changes to a submission, enforcing
// the status workflow: content changes only while the submission is a draft,
// and status changes only along an allowed transition.
func UpdateSubmission(ctx context.Context, repo repositories.SubmissionRepository, submission *models.Submission, changes repositories.SubmissionChanges) error {
	if err := auth.Authorize(ctx, policies.UpdateSubmission(submission)); err != nil {
		return err
	}

	if changes.Status != nil && *changes.Status == submission.Status {
		changes.Status = nil
	}

	if changes.Judul != nil || changes.Deskripsi != nil {
		if !submission.Status.IsEditable() {
			return apierror.ErrSubmissionLocked
		}
	}

	if changes.Status != nil {
		next := *changes.Status
		if !submission.Status.CanTransitionTo(next) {
			return apierror.InvalidTransition(responses.StatusName(submission.Status), responses.StatusName(next))
		}
		if err := auth.Authorize(ctx, policies.ChangeSubmissionStatus(submission, next)); err != nil {
			return err
		}
	}

	return repo.Update(ctx, submission, changes)
}

// DeleteSubmission soft-deletes a submission. Owners may delete only drafts;
// admins may delete a submission in any status.
func DeleteSubmission(ctx context.Context, repo repositories.SubmissionRepository, user *models.User, submission *models.Submission) error {
	if err := auth.Authorize(ctx, policies.DeleteSubmission(submission)); err != nil {
		return err
	}

	if !user.IsAdmin() && !submission.Status.IsEditable() {
		return apierror.ErrSubmissionLocked
	}

	return repo.Delete(ctx, submission)
}
