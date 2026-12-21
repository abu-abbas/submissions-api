package unit_test

import (
	"testing"
	"time"

	"go.laravel.com/pagination"

	"app/database/factories"
	"app/models"
	"app/repositories"
	"app/tests"
)

func TestTheSubmissionRepositoryFiltersByOwnerAndStatus(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Create(factories.Submission.For(user))
	submitted := client.Create(factories.Submission.For(user).State(factories.Submitted))
	client.Create(factories.Submission.State(factories.Submitted))

	repo := repositories.Submissions{}
	status := models.StatusSubmitted

	page, err := repo.Paginate(client.Context(), repositories.SubmissionFilter{
		OwnerID: &user.ID,
		Status:  &status,
		Sort:    "created_at",
		Desc:    true,
		Page:    pagination.Page{Number: 1, Size: 10},
	})
	if err != nil {
		t.Fatal(err)
	}

	if page.Total() != 1 || page.Items()[0].ID != submitted.ID {
		t.Errorf("want only submission %d, got %+v", submitted.ID, page.Items())
	}
}

func TestTheSubmissionRepositoryRejectsUnknownSortColumns(t *testing.T) {
	client := tests.New(t)
	client.CreateMany(2, factories.Submission)

	page, err := repositories.Submissions{}.Paginate(client.Context(), repositories.SubmissionFilter{
		Sort: "password; drop table users",
		Page: pagination.Page{Number: 1, Size: 10},
	})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total() != 2 {
		t.Errorf("total = %d, want 2", page.Total())
	}
}

func TestSoftDeletedSubmissionsAreHidden(t *testing.T) {
	client := tests.New(t)
	submission := client.Create(factories.Submission)
	repo := repositories.Submissions{}

	if err := repo.Delete(client.Context(), &submission); err != nil {
		t.Fatal(err)
	}

	client.AssertModelExists(&submission)
	if submission.DeletedAt == nil {
		t.Error("deleted_at wasn't set")
	}
	if _, err := repo.Find(client.Context(), submission.ID); err == nil {
		t.Error("Find returned a soft-deleted submission")
	}

	page, err := repo.Paginate(client.Context(), repositories.SubmissionFilter{Page: pagination.Page{Number: 1, Size: 10}})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total() != 0 {
		t.Errorf("the list holds %d soft-deleted submissions", page.Total())
	}
}

func TestUpdatesWriteOnlyTheChangedColumns(t *testing.T) {
	client := tests.New(t)
	submission := client.Create(factories.Submission)
	title := "Judul revisi"

	if err := (repositories.Submissions{}).Update(client.Context(), &submission, repositories.SubmissionChanges{Judul: &title}); err != nil {
		t.Fatal(err)
	}

	stored := client.Find[models.Submission](submission.ID)
	if stored.Judul != title || stored.Deskripsi != submission.Deskripsi || stored.Status != models.StatusDraft {
		t.Errorf("unexpected row: %+v", stored)
	}
}

func TestTokensAreHashedAndExpire(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	repo := repositories.Tokens{}
	ctx := client.Context()

	plain, token, err := repo.Issue(ctx, &user, "test", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if token.TokenHash == plain || token.TokenHash != repositories.HashToken(plain) || len(token.TokenHash) != 64 {
		t.Errorf("the stored token isn't a SHA-256 hash: %q", token.TokenHash)
	}

	found, err := repo.FindUser(ctx, plain)
	if err != nil || found == nil || found.ID != user.ID {
		t.Fatalf("FindUser = %v, %v", found, err)
	}

	for _, bad := range []string{"", "sapi_nope", plain + "x", "Bearer " + plain} {
		if found, _ := repo.FindUser(ctx, bad); found != nil {
			t.Errorf("FindUser(%q) found user %d", bad, found.ID)
		}
	}

	client.Travel(2 * time.Hour)

	if found, _ := repo.FindUser(client.Context(), plain); found != nil {
		t.Error("an expired token still authenticates")
	}

	deleted, err := repo.PruneExpired(client.Context())
	if err != nil || deleted != 1 {
		t.Errorf("PruneExpired = %d, %v", deleted, err)
	}
}

func TestRevokedTokensStopWorking(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	repo := repositories.Tokens{}

	plain, _, err := repo.Issue(client.Context(), &user, "test", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.Revoke(client.Context(), plain); err != nil {
		t.Fatal(err)
	}

	if found, _ := repo.FindUser(client.Context(), plain); found != nil {
		t.Error("a revoked token still authenticates")
	}
}
