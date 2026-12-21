package models

import (
	"time"

	"go.laravel.com/model"
)

// Status adalah status workflow pengajuan. Nilainya disimpan di database
// sesuai spesifikasi (draft, diajukan, disetujui, ditolak).
type Status string

const (
	StatusDraft     Status = "draft"
	StatusSubmitted Status = "diajukan"
	StatusApproved  Status = "disetujui"
	StatusRejected  Status = "ditolak"
)

// Statuses lists every status in workflow order.
var Statuses = []Status{StatusDraft, StatusSubmitted, StatusApproved, StatusRejected}

// transitions maps each status to the statuses it may move to next.
var transitions = map[Status][]Status{
	StatusDraft:     {StatusSubmitted},
	StatusSubmitted: {StatusApproved, StatusRejected},
	StatusRejected:  {StatusDraft},
	StatusApproved:  {},
}

// CanTransitionTo reports whether the workflow allows moving from s to next.
func (s Status) CanTransitionTo(next Status) bool {
	for _, allowed := range transitions[s] {
		if allowed == next {
			return true
		}
	}

	return false
}

// IsReview reports whether moving to s is a reviewer's decision.
func (s Status) IsReview() bool {
	return s == StatusApproved || s == StatusRejected
}

// IsEditable reports whether the title and description may still change.
func (s Status) IsEditable() bool {
	return s == StatusDraft
}

// Submission memetakan tabel pengajuans. Nama field mengikuti kolom database;
// transposisi ke nama field API ada di package responses.
type Submission struct {
	model.Model

	ID        int64      `json:"id"`
	Judul     string     `json:"judul"`
	Deskripsi string     `json:"deskripsi"`
	Status    Status     `json:"status" db:",default"`
	UserID    int64      `json:"user_id"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

func (Submission) TableName() string {
	return "pengajuans"
}
