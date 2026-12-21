package requests

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
	"app/repositories"
	"app/responses"
)

const (
	TitleMaxLength       = 255
	DescriptionMaxLength = 5000
	DefaultPerPage       = 15
	MaxPerPage           = 100
)

type StoreSubmission struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

func (f *StoreSubmission) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Min(3), rule.Max(TitleMaxLength)),
		rule.Field(&f.Description, rule.Required, rule.Max(DescriptionMaxLength)),
	)
}

// Submission transposes the API fields into a new draft for owner.
func (f *StoreSubmission) Submission(owner *models.User) models.Submission {
	return models.Submission{
		Judul:     f.Title,
		Deskripsi: f.Description,
		Status:    models.StatusDraft,
		UserID:    owner.ID,
	}
}

// UpdateSubmission accepts any subset of fields (PUT and PATCH alike), so a
// client may change the content, the status, or both.
type UpdateSubmission struct {
	Title       validation.Sometimes[string] `json:"title"`
	Description validation.Sometimes[string] `json:"description"`
	Status      validation.Sometimes[string] `json:"status" transform:"lowercase"`
}

func (f *UpdateSubmission) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Min(3), rule.Max(TitleMaxLength)),
		rule.Field(&f.Description, rule.Required, rule.Max(DescriptionMaxLength)),
		rule.Field(&f.Status, rule.Required, rule.In(responses.StatusNames()...)),
	)
}

// Changes transposes the validated fields into database columns.
func (f *UpdateSubmission) Changes() repositories.SubmissionChanges {
	var changes repositories.SubmissionChanges
	if title, ok := f.Title.Get(); ok {
		changes.Judul = &title
	}
	if description, ok := f.Description.Get(); ok {
		changes.Deskripsi = &description
	}
	if name, ok := f.Status.Get(); ok {
		if status, ok := responses.ParseStatus(name); ok {
			changes.Status = &status
		}
	}

	return changes
}

// SubmissionFilters reads the list's query string, such as
// ?status=submitted&sort=created_at&order=desc&per_page=20&page=2.
type SubmissionFilters struct {
	Status  string `json:"status" transform:"lowercase"`
	Sort    string `json:"sort" transform:"lowercase"`
	Order   string `json:"order" transform:"lowercase"`
	PerPage int    `json:"per_page"`
}

func (f *SubmissionFilters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.In(responses.StatusNames()...)),
		rule.Field(&f.Sort, rule.In(SortFields()...)),
		rule.Field(&f.Order, rule.In("asc", "desc")),
		rule.Field(&f.PerPage, rule.Between(1, MaxPerPage)),
	)
}

// sortColumns transposes API sort fields into allow-listed columns.
var sortColumns = map[string]string{
	"created_at": "created_at",
	"updated_at": "updated_at",
	"title":      "judul",
	"status":     "status",
	"id":         "id",
}

func SortFields() []string {
	return []string{"created_at", "updated_at", "title", "status", "id"}
}

// Filter builds the repository filter. Unknown or missing values fall back to
// the newest submissions first.
func (f *SubmissionFilters) Filter() repositories.SubmissionFilter {
	filter := repositories.SubmissionFilter{Sort: "created_at", Desc: f.Order != "asc"}

	if column, ok := sortColumns[f.Sort]; ok {
		filter.Sort = column
	}
	if status, ok := responses.ParseStatus(f.Status); ok {
		filter.Status = &status
	}

	return filter
}

// Size returns the page size, defaulting to DefaultPerPage.
func (f *SubmissionFilters) Size() int {
	if f.PerPage < 1 || f.PerPage > MaxPerPage {
		return DefaultPerPage
	}

	return f.PerPage
}
