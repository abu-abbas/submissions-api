// Package policies berisi aturan otorisasi: siapa yang boleh melakukan aksi.
// Aturan kapan sebuah aksi boleh (berdasarkan status) ada di package actions.
package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

func ViewSubmission(submission *models.Submission) auth.Ability[models.User] {
	return orAdmin(func(_ context.Context, user *models.User) error {
		return auth.Allow(owns(user, submission))
	})
}

func UpdateSubmission(submission *models.Submission) auth.Ability[models.User] {
	return orAdmin(func(_ context.Context, user *models.User) error {
		return auth.Allow(owns(user, submission))
	})
}

func DeleteSubmission(submission *models.Submission) auth.Ability[models.User] {
	return orAdmin(func(_ context.Context, user *models.User) error {
		return auth.Allow(owns(user, submission))
	})
}

// ChangeSubmissionStatus allows reviewers (admins) to approve or reject, and
// owners to submit a draft or reopen a rejected submission.
func ChangeSubmissionStatus(submission *models.Submission, next models.Status) auth.Ability[models.User] {
	return orAdmin(func(_ context.Context, user *models.User) error {
		if next.IsReview() {
			return auth.Deny("Only an admin can approve or reject a submission.")
		}

		return auth.Allow(owns(user, submission))
	})
}

func orAdmin(ability auth.Ability[models.User]) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if user.IsAdmin() {
			return nil
		}

		return ability(ctx, user)
	}
}

func owns(user *models.User, submission *models.Submission) bool {
	return user.ID == submission.UserID
}
