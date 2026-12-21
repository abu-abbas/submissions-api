package unit_test

import (
	"context"
	"errors"
	"testing"

	"go.laravel.com/pagination"
	"go.laravel.com/web"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/repositories"
	"app/support/apierror"
	"app/tests"
)

// fakeSubmissions is an in-memory SubmissionRepository. The actions only see
// the interface, so their workflow rules are tested without a database write.
type fakeSubmissions struct {
	updated []repositories.SubmissionChanges
	deleted []int64
}

func (f *fakeSubmissions) Paginate(context.Context, repositories.SubmissionFilter) (*pagination.Paginator[models.Submission], error) {
	return pagination.New([]models.Submission{}, 0, pagination.Page{Number: 1, Size: 15}), nil
}

func (f *fakeSubmissions) Find(context.Context, int64) (models.Submission, error) {
	return models.Submission{}, nil
}

func (f *fakeSubmissions) Create(context.Context, *models.Submission) error { return nil }

func (f *fakeSubmissions) Update(_ context.Context, submission *models.Submission, changes repositories.SubmissionChanges) error {
	f.updated = append(f.updated, changes)
	if changes.Status != nil {
		submission.Status = *changes.Status
	}

	return nil
}

func (f *fakeSubmissions) Delete(_ context.Context, submission *models.Submission) error {
	f.deleted = append(f.deleted, submission.ID)

	return nil
}

func TestOwnersSubmitTheirDraft(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	ctx := client.ActingAs(&owner).Context()
	repo := &fakeSubmissions{}
	submission := models.Submission{ID: 1, UserID: owner.ID, Status: models.StatusDraft}
	next := models.StatusSubmitted

	if err := actions.UpdateSubmission(ctx, repo, &submission, repositories.SubmissionChanges{Status: &next}); err != nil {
		t.Fatal(err)
	}
	if len(repo.updated) != 1 || submission.Status != models.StatusSubmitted {
		t.Errorf("the draft wasn't submitted: %+v", repo.updated)
	}
}

func TestOwnersCannotApprove(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	ctx := client.ActingAs(&owner).Context()
	repo := &fakeSubmissions{}
	submission := models.Submission{ID: 1, UserID: owner.ID, Status: models.StatusSubmitted}
	next := models.StatusApproved

	err := actions.UpdateSubmission(ctx, repo, &submission, repositories.SubmissionChanges{Status: &next})

	if web.StatusOf(err) != 403 || len(repo.updated) != 0 {
		t.Errorf("want a 403 and no update, got %v and %d updates", err, len(repo.updated))
	}
}

func TestInvalidTransitionsAreRejectedBeforeWriting(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	ctx := client.ActingAs(&admin).Context()
	repo := &fakeSubmissions{}
	submission := models.Submission{ID: 1, UserID: admin.ID + 1, Status: models.StatusApproved}
	next := models.StatusDraft

	err := actions.UpdateSubmission(ctx, repo, &submission, repositories.SubmissionChanges{Status: &next})

	if apierror.CodeOf(err) != apierror.CodeInvalidTransition || len(repo.updated) != 0 {
		t.Errorf("want INVALID_STATUS_TRANSITION, got %v", err)
	}
}

func TestContentChangesNeedADraft(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	ctx := client.ActingAs(&owner).Context()
	repo := &fakeSubmissions{}
	submission := models.Submission{ID: 1, UserID: owner.ID, Status: models.StatusRejected}
	title := "Revisi"

	err := actions.UpdateSubmission(ctx, repo, &submission, repositories.SubmissionChanges{Judul: &title})

	if !errors.Is(err, apierror.ErrSubmissionLocked) || len(repo.updated) != 0 {
		t.Errorf("want SUBMISSION_LOCKED, got %v", err)
	}
}

func TestOwnersDeleteOnlyDraftsButAdminsDeleteAny(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	admin := client.Create(factories.User.State(factories.Admin))
	repo := &fakeSubmissions{}
	submitted := models.Submission{ID: 1, UserID: owner.ID, Status: models.StatusSubmitted}

	err := actions.DeleteSubmission(client.ActingAs(&owner).Context(), repo, &owner, &submitted)
	if !errors.Is(err, apierror.ErrSubmissionLocked) {
		t.Errorf("owner deleting a submitted submission: %v", err)
	}

	if err := actions.DeleteSubmission(client.ActingAs(&admin).Context(), repo, &admin, &submitted); err != nil {
		t.Errorf("admin deleting: %v", err)
	}
	if len(repo.deleted) != 1 {
		t.Errorf("deleted = %v, want one", repo.deleted)
	}
}
