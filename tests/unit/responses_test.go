package unit_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"app/models"
	"app/responses"
)

func TestSubmissionsAreTransposedIntoAPIFields(t *testing.T) {
	created := time.Date(2026, 12, 21, 8, 0, 0, 0, time.UTC)
	submission := models.Submission{
		ID:        7,
		Judul:     "Pengadaan printer",
		Deskripsi: "Printer lantai 3 rusak.",
		Status:    models.StatusSubmitted,
		UserID:    3,
		CreatedAt: created,
		UpdatedAt: created,
		User:      &models.User{ID: 3, Name: "Budi", Email: "budi@example.com", Password: "secret-hash", Role: models.RoleUser},
	}

	resource := responses.FromSubmission(submission)

	if resource.Title != "Pengadaan printer" || resource.Description != "Printer lantai 3 rusak." {
		t.Errorf("content wasn't transposed: %+v", resource)
	}
	if resource.Status != "submitted" {
		t.Errorf("status = %q, want submitted", resource.Status)
	}
	if resource.OwnerID != 3 || resource.Owner == nil || resource.Owner.Name != "Budi" {
		t.Errorf("owner wasn't transposed: %+v", resource.Owner)
	}

	encoded, err := json.Marshal(resource)
	if err != nil {
		t.Fatal(err)
	}
	for _, column := range []string{"judul", "deskripsi", "diajukan", "user_id", "secret-hash", "password"} {
		if strings.Contains(string(encoded), column) {
			t.Errorf("JSON exposes %q: %s", column, encoded)
		}
	}
}

func TestTheOwnerIsLeftOutWhenNotLoaded(t *testing.T) {
	encoded, err := json.Marshal(responses.FromSubmission(models.Submission{ID: 1, Status: models.StatusDraft}))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), `"owner"`) {
		t.Errorf("JSON has an owner: %s", encoded)
	}
}

func TestStatusNamesMapBothWays(t *testing.T) {
	cases := map[models.Status]string{
		models.StatusDraft:     "draft",
		models.StatusSubmitted: "submitted",
		models.StatusApproved:  "approved",
		models.StatusRejected:  "rejected",
	}

	for status, name := range cases {
		if got := responses.StatusName(status); got != name {
			t.Errorf("StatusName(%s) = %q, want %q", status, got, name)
		}
		if got, ok := responses.ParseStatus(name); !ok || got != status {
			t.Errorf("ParseStatus(%q) = %q, %v", name, got, ok)
		}
		if got, ok := responses.ParseStatus(string(status)); !ok || got != status {
			t.Errorf("ParseStatus(%q) = %q, %v", status, got, ok)
		}
	}

	if _, ok := responses.ParseStatus("archived"); ok {
		t.Error("ParseStatus accepted an unknown status")
	}
}

func TestStatusNamesListEveryAcceptedValueOnce(t *testing.T) {
	names := responses.StatusNames()
	want := []string{"draft", "submitted", "approved", "rejected", "diajukan", "disetujui", "ditolak"}

	if !slices.Equal(names, want) {
		t.Errorf("StatusNames() = %v, want %v", names, want)
	}
}
