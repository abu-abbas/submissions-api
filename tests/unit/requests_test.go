package unit_test

import (
	"testing"

	"go.laravel.com/validation"

	"app/models"
	"app/requests"
	"app/tests"
)

func TestUpdateRequestsTransposeIntoColumns(t *testing.T) {
	form := requests.UpdateSubmission{
		Title:  validation.Sometimes[string]{Value: "Judul", Present: true},
		Status: validation.Sometimes[string]{Value: "approved", Present: true},
	}

	changes := form.Changes()

	if changes.Judul == nil || *changes.Judul != "Judul" {
		t.Errorf("judul = %v", changes.Judul)
	}
	if changes.Deskripsi != nil {
		t.Errorf("deskripsi should be untouched, got %q", *changes.Deskripsi)
	}
	if changes.Status == nil || *changes.Status != models.StatusApproved {
		t.Errorf("status = %v, want disetujui", changes.Status)
	}
}

func TestEmptyUpdatesChangeNothing(t *testing.T) {
	var form requests.UpdateSubmission
	if !form.Changes().IsEmpty() {
		t.Error("an empty update has changes")
	}
}

func TestStoreRequestsBuildADraftForTheOwner(t *testing.T) {
	form := requests.StoreSubmission{Title: "Cuti tahunan", Description: "Cuti 3 hari."}

	submission := form.Submission(&models.User{ID: 9})

	if submission.Judul != "Cuti tahunan" || submission.Deskripsi != "Cuti 3 hari." {
		t.Errorf("content wasn't transposed: %+v", submission)
	}
	if submission.Status != models.StatusDraft || submission.UserID != 9 {
		t.Errorf("want a draft for user 9, got %+v", submission)
	}
}

func TestFiltersAllowListSortColumns(t *testing.T) {
	cases := []struct {
		filters  requests.SubmissionFilters
		sort     string
		desc     bool
		hasState bool
	}{
		{requests.SubmissionFilters{}, "created_at", true, false},
		{requests.SubmissionFilters{Sort: "title", Order: "asc"}, "judul", false, false},
		{requests.SubmissionFilters{Sort: "password", Order: "desc"}, "created_at", true, false},
		{requests.SubmissionFilters{Status: "submitted"}, "created_at", true, true},
		{requests.SubmissionFilters{Status: "unknown"}, "created_at", true, false},
	}

	for _, c := range cases {
		filter := c.filters.Filter()
		if filter.Sort != c.sort || filter.Desc != c.desc || (filter.Status != nil) != c.hasState {
			t.Errorf("%+v gave %+v", c.filters, filter)
		}
	}
}

func TestPageSizeIsBounded(t *testing.T) {
	for perPage, want := range map[int]int{0: 15, 1: 1, 50: 50, 100: 100, 101: 15, -1: 15} {
		filters := requests.SubmissionFilters{PerPage: perPage}
		if got := filters.Size(); got != want {
			t.Errorf("Size() with per_page %d = %d, want %d", perPage, got, want)
		}
	}
}

func TestSubmissionRulesRejectInvalidInput(t *testing.T) {
	client := tests.New(t)

	failed, err := validation.Validate(client.Context(), &requests.StoreSubmission{Title: "ab"})
	if err != nil {
		t.Fatal(err)
	}
	if failed.Messages("title") == nil || failed.Messages("description") == nil {
		t.Errorf("want title and description errors, got %v", failed)
	}

	long := make([]byte, requests.DescriptionMaxLength+1)
	for i := range long {
		long[i] = 'a'
	}
	failed, err = validation.Validate(client.Context(), &requests.StoreSubmission{Title: "Judul", Description: string(long)})
	if err != nil {
		t.Fatal(err)
	}
	if failed.Messages("description") == nil {
		t.Error("an oversized description passed")
	}

	failed, err = validation.Validate(client.Context(), &requests.Login{Email: "budi@example.com", Password: "password"})
	if err != nil {
		t.Fatal(err)
	}
	if len(failed) != 0 {
		t.Errorf("a valid login failed: %v", failed)
	}

	login := requests.Login{}
	if login.TokenName() != "api" {
		t.Errorf("TokenName() = %q, want api", login.TokenName())
	}
}
