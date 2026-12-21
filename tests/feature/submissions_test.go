package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
)

func TestUsersCanCreateASubmission(t *testing.T) {
	client := newClient(t)
	user := newUser(client)

	client.ActingAs(&user).PostJSON("/api/submissions", map[string]any{
		"title":       "Permohonan laptop baru",
		"description": "Laptop lama rusak dan tidak bisa diperbaiki.",
		"status":      "approved",
		"user_id":     999,
	}).AssertCreated().AssertJSONMatches(func(j *webtest.JSON) {
		j.Scope("data", func(data *webtest.JSON) {
			data.Has("id").
				Equals("title", "Permohonan laptop baru").
				Equals("description", "Laptop lama rusak dan tidak bisa diperbaiki.").
				Equals("status", "draft").
				Equals("owner_id", user.ID).
				Has("created_at").
				Has("updated_at").
				Missing("judul").
				Missing("deleted_at")
		})
	})

	client.AssertDatabaseHas("pengajuans", db.Values{
		"judul":      "Permohonan laptop baru",
		"deskripsi":  "Laptop lama rusak dan tidak bisa diperbaiki.",
		"status":     "draft",
		"user_id":    user.ID,
		"deleted_at": nil,
	})
}

func TestCreatingASubmissionValidatesItsInput(t *testing.T) {
	client := newClient(t)
	user := newUser(client)

	client.ActingAs(&user).PostJSON("/api/submissions", map[string]any{"title": "ab"}).
		AssertUnprocessable().
		AssertInvalid("title", "description").
		AssertJSONMatches(func(j *webtest.JSON) {
			j.Equals("error_code", "VALIDATION_FAILED").Has("message").Has("request_id").Has("errors")
		})

	client.AssertDatabaseEmpty("pengajuans")
}

func TestUsersOnlyListTheirOwnSubmissions(t *testing.T) {
	client := newClient(t)
	user := newUser(client)
	mine := client.CreateMany(2, factories.Submission.For(user))
	client.Create(factories.Submission)

	client.ActingAs(&user).GetJSON("/api/submissions").
		AssertOK().
		AssertJSONCount("data", 2).
		AssertJSONPath("meta.total", 2).
		AssertJSONFragment(map[string]any{"id": mine[0].ID}).
		AssertJSONFragment(map[string]any{"id": mine[1].ID})
}

func TestAdminsListEverySubmission(t *testing.T) {
	client := newClient(t)
	admin := newAdmin(client)
	client.CreateMany(3, factories.Submission)

	client.ActingAs(&admin).GetJSON("/api/submissions").AssertOK().AssertJSONCount("data", 3)
}

func TestTheListCanBeFilteredSortedAndPaginated(t *testing.T) {
	client := newClient(t)
	user := newUser(client)
	client.Create(factories.Submission.For(user), func(s *models.Submission) { s.Judul = "Draft" })
	client.Create(factories.Submission.For(user).State(factories.Submitted), func(s *models.Submission) { s.Judul = "Beta" })
	client.Create(factories.Submission.For(user).State(factories.Submitted), func(s *models.Submission) { s.Judul = "Alfa" })

	acting := client.ActingAs(&user)

	acting.GetJSON("/api/submissions?status=submitted&sort=title&order=asc").
		AssertOK().
		AssertJSONCount("data", 2).
		AssertJSONPath("data.0.title", "Alfa").
		AssertJSONPath("data.1.title", "Beta")

	acting.GetJSON("/api/submissions?status=diajukan&sort=created_at&order=desc").
		AssertOK().
		AssertJSONCount("data", 2).
		AssertJSONPath("data.0.status", "submitted")

	acting.GetJSON("/api/submissions?per_page=1&page=2&sort=title&order=asc").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.title", "Beta").
		AssertJSONPath("meta.current_page", 2).
		AssertJSONPath("meta.per_page", 1).
		AssertJSONPath("meta.last_page", 3)
}

func TestUnknownSortColumnsFallBackToTheDefault(t *testing.T) {
	client := newClient(t)
	user := newUser(client)
	client.CreateMany(2, factories.Submission.For(user))

	client.ActingAs(&user).GetJSON("/api/submissions?sort=password;drop%20table&order=sideways&per_page=5000").
		AssertOK().
		AssertJSONCount("data", 2).
		AssertJSONPath("meta.per_page", 15)
}

func TestUsersCanViewTheirOwnSubmission(t *testing.T) {
	client := newClient(t)
	user := newUser(client)
	submission := client.Create(factories.Submission.For(user))

	client.ActingAs(&user).GetJSON(fmt.Sprintf("/api/submissions/%d", submission.ID)).
		AssertOK().
		AssertJSONPath("data.id", submission.ID).
		AssertJSONPath("data.title", submission.Judul)
}

func TestUsersCannotViewOtherUsersSubmissions(t *testing.T) {
	client := newClient(t)
	user := newUser(client)
	other := client.Create(factories.Submission)

	client.ActingAs(&user).GetJSON(fmt.Sprintf("/api/submissions/%d", other.ID)).
		AssertForbidden().
		AssertJSONPath("error_code", "FORBIDDEN")
}

func TestAdminsCanViewAnySubmission(t *testing.T) {
	client := newClient(t)
	admin := newAdmin(client)
	other := client.Create(factories.Submission)

	client.ActingAs(&admin).GetJSON(fmt.Sprintf("/api/submissions/%d", other.ID)).AssertOK()
}

func TestMissingSubmissionsAreNotFound(t *testing.T) {
	client := newClient(t)
	user := newUser(client)

	client.ActingAs(&user).GetJSON("/api/submissions/999999").
		AssertNotFound().
		AssertJSONPath("error_code", "NOT_FOUND").
		AssertJSONPath("message", "Submission not found.")

	client.ActingAs(&user).GetJSON("/api/submissions/abc").AssertNotFound()
}

func TestOwnersCanUpdateTheirDraft(t *testing.T) {
	client := newClient(t)
	user := newUser(client)
	submission := client.Create(factories.Submission.For(user))

	client.ActingAs(&user).PutJSON(fmt.Sprintf("/api/submissions/%d", submission.ID), map[string]any{
		"title":       "Judul baru",
		"description": "Deskripsi baru",
	}).AssertOK().
		AssertJSONPath("data.title", "Judul baru").
		AssertJSONPath("data.description", "Deskripsi baru").
		AssertJSONPath("data.status", "draft")

	client.AssertDatabaseHas("pengajuans", db.Values{"id": submission.ID, "judul": "Judul baru", "deskripsi": "Deskripsi baru"})
}

func TestUpdatingValidatesItsInput(t *testing.T) {
	client := newClient(t)
	user := newUser(client)
	submission := client.Create(factories.Submission.For(user))

	client.ActingAs(&user).PutJSON(fmt.Sprintf("/api/submissions/%d", submission.ID), map[string]any{
		"title":  "",
		"status": "archived",
	}).AssertUnprocessable().AssertInvalid("title", "status").AssertValid("description")
}

func TestUsersCannotUpdateOtherUsersSubmissions(t *testing.T) {
	client := newClient(t)
	user := newUser(client)
	other := client.Create(factories.Submission)

	client.ActingAs(&user).PutJSON(fmt.Sprintf("/api/submissions/%d", other.ID), map[string]any{"title": "Diambil alih"}).
		AssertForbidden()

	client.AssertDatabaseMissing("pengajuans", db.Values{"judul": "Diambil alih"})
}

func TestSubmittedSubmissionsAreLockedForEditing(t *testing.T) {
	client := newClient(t)
	user := newUser(client)
	submission := client.Create(factories.Submission.For(user).State(factories.Submitted))

	client.ActingAs(&user).PutJSON(fmt.Sprintf("/api/submissions/%d", submission.ID), map[string]any{"title": "Ubah diam-diam"}).
		AssertConflict().
		AssertJSONPath("error_code", "SUBMISSION_LOCKED")
}

func TestTheStatusWorkflow(t *testing.T) {
	client := newClient(t)
	user := newUser(client)
	admin := newAdmin(client)
	submission := client.Create(factories.Submission.For(user))
	path := fmt.Sprintf("/api/submissions/%d", submission.ID)

	client.ActingAs(&user).PutJSON(path, map[string]any{"status": "approved"}).
		AssertConflict().
		AssertJSONPath("error_code", "INVALID_STATUS_TRANSITION")

	client.ActingAs(&user).PutJSON(path, map[string]any{"status": "submitted"}).
		AssertOK().
		AssertJSONPath("data.status", "submitted")
	client.AssertDatabaseHas("pengajuans", db.Values{"id": submission.ID, "status": "diajukan"})

	client.ActingAs(&user).PutJSON(path, map[string]any{"status": "approved"}).
		AssertForbidden().
		AssertJSONPath("message", "Only an admin can approve or reject a submission.")

	client.ActingAs(&admin).PutJSON(path, map[string]any{"status": "rejected"}).
		AssertOK().
		AssertJSONPath("data.status", "rejected")

	client.ActingAs(&user).PutJSON(path, map[string]any{"status": "draft"}).
		AssertOK().
		AssertJSONPath("data.status", "draft")

	client.ActingAs(&user).PatchJSON(path, map[string]any{"status": "diajukan"}).AssertOK()

	client.ActingAs(&admin).PutJSON(path, map[string]any{"status": "disetujui"}).
		AssertOK().
		AssertJSONPath("data.status", "approved")

	client.ActingAs(&admin).PutJSON(path, map[string]any{"status": "draft"}).
		AssertConflict().
		AssertJSONPath("error_code", "INVALID_STATUS_TRANSITION")
}

func TestOwnersCanSoftDeleteTheirDraft(t *testing.T) {
	client := newClient(t)
	user := newUser(client)
	submission := client.Create(factories.Submission.For(user))
	path := fmt.Sprintf("/api/submissions/%d", submission.ID)

	client.ActingAs(&user).DeleteJSON(path).AssertNoContent()

	client.AssertDatabaseHas("pengajuans", db.Values{"id": submission.ID})
	client.AssertDatabaseMissing("pengajuans", db.Values{"id": submission.ID, "deleted_at": nil})

	client.ActingAs(&user).GetJSON(path).AssertNotFound()
	client.ActingAs(&user).GetJSON("/api/submissions").AssertJSONCount("data", 0)
	client.ActingAs(&user).DeleteJSON(path).AssertNotFound()
}

func TestOwnersCannotDeleteSubmittedSubmissions(t *testing.T) {
	client := newClient(t)
	user := newUser(client)
	submission := client.Create(factories.Submission.For(user).State(factories.Submitted))

	client.ActingAs(&user).DeleteJSON(fmt.Sprintf("/api/submissions/%d", submission.ID)).
		AssertConflict().
		AssertJSONPath("error_code", "SUBMISSION_LOCKED")
}

func TestUsersCannotDeleteOtherUsersSubmissions(t *testing.T) {
	client := newClient(t)
	user := newUser(client)
	other := client.Create(factories.Submission)

	client.ActingAs(&user).DeleteJSON(fmt.Sprintf("/api/submissions/%d", other.ID)).AssertForbidden()

	client.AssertDatabaseHas("pengajuans", db.Values{"id": other.ID, "deleted_at": nil})
}

func TestAdminsCanDeleteAnySubmission(t *testing.T) {
	client := newClient(t)
	admin := newAdmin(client)
	approved := client.Create(factories.Submission.State(factories.Approved))

	client.ActingAs(&admin).DeleteJSON(fmt.Sprintf("/api/submissions/%d", approved.ID)).AssertNoContent()

	client.AssertDatabaseMissing("pengajuans", db.Values{"id": approved.ID, "deleted_at": nil})
}

func TestResponsesCarrySecurityHeadersAndARequestID(t *testing.T) {
	client := newClient(t)
	user := newUser(client)

	client.ActingAs(&user).GetJSON("/api/submissions").
		AssertOK().
		AssertHeader("X-Content-Type-Options", "nosniff").
		AssertHeader("X-Frame-Options", "DENY").
		AssertHeader("Cache-Control", "no-store").
		AssertHeaderContains("Content-Security-Policy", "default-src 'none'").
		AssertHeaderPresent("X-Request-Id").
		AssertHeaderPresent("X-RateLimit-Remaining")

	response := client.GetJSON("/api/submissions").AssertUnauthorized()
	if got := response.JSON[map[string]any]()["request_id"]; got != response.Header.Get("X-Request-Id") {
		t.Errorf("request_id %v doesn't match the X-Request-Id header %q", got, response.Header.Get("X-Request-Id"))
	}
}

func TestUnknownRoutesUseTheErrorFormat(t *testing.T) {
	client := newClient(t)

	client.GetJSON("/api/does-not-exist").
		AssertNotFound().
		AssertJSONMatches(func(j *webtest.JSON) {
			j.Equals("message", "Not Found").Equals("error_code", "NOT_FOUND").Has("request_id")
		})
}
