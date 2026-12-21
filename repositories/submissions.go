// Package repositories memisahkan akses data dari handler. Handler hanya
// mengenal interface di sini, sehingga sumber data bisa diganti (misalnya
// database lain) atau dipalsukan di unit test tanpa mengubah handler.
package repositories

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"app/models"
)

// SortableColumns adalah allow-list kolom yang boleh dipakai untuk sort.
// Nilai sort dari client tidak pernah masuk ke query tanpa lolos daftar ini.
var SortableColumns = []string{"created_at", "updated_at", "judul", "status", "id"}

// SubmissionFilter describes one page of the submission list.
type SubmissionFilter struct {
	// OwnerID limits the list to one user's submissions; nil lists everyone's.
	OwnerID *int64
	Status  *models.Status
	Sort    string
	Desc    bool
	Page    pagination.Page
}

// SubmissionChanges lists the columns an update may write. A nil field keeps
// the current value.
type SubmissionChanges struct {
	Judul     *string
	Deskripsi *string
	Status    *models.Status
}

// IsEmpty reports whether the changes write nothing.
func (c SubmissionChanges) IsEmpty() bool {
	return c.Judul == nil && c.Deskripsi == nil && c.Status == nil
}

type SubmissionRepository interface {
	Paginate(ctx context.Context, filter SubmissionFilter) (*pagination.Paginator[models.Submission], error)
	Find(ctx context.Context, id int64) (models.Submission, error)
	Create(ctx context.Context, submission *models.Submission) error
	Update(ctx context.Context, submission *models.Submission, changes SubmissionChanges) error
	Delete(ctx context.Context, submission *models.Submission) error
}

// Submissions is the database-backed [SubmissionRepository].
type Submissions struct{}

var _ SubmissionRepository = Submissions{}

func (Submissions) Paginate(ctx context.Context, filter SubmissionFilter) (*pagination.Paginator[models.Submission], error) {
	query := active()

	if filter.OwnerID != nil {
		query = query.WhereEq("user_id", *filter.OwnerID)
	}
	if filter.Status != nil {
		query = query.WhereEq("status", *filter.Status)
	}

	sort := allowedSort(filter.Sort)
	if filter.Desc {
		query = query.OrderByDesc(sort)
	} else {
		query = query.OrderBy(sort)
	}
	if sort != "id" {
		query = query.OrderByDesc("id")
	}

	page, err := query.Paginate(ctx, filter.Page)
	if err != nil {
		return nil, fmt.Errorf("listing submissions: %w", err)
	}

	return page, nil
}

func (Submissions) Find(ctx context.Context, id int64) (models.Submission, error) {
	return active().Find(ctx, id)
}

func (Submissions) Create(ctx context.Context, submission *models.Submission) error {
	if err := model.Create(ctx, submission); err != nil {
		return fmt.Errorf("creating submission: %w", err)
	}

	return nil
}

func (Submissions) Update(ctx context.Context, submission *models.Submission, changes SubmissionChanges) error {
	values := db.Values{}
	if changes.Judul != nil {
		values["judul"] = *changes.Judul
	}
	if changes.Deskripsi != nil {
		values["deskripsi"] = *changes.Deskripsi
	}
	if changes.Status != nil {
		values["status"] = *changes.Status
	}
	if len(values) == 0 {
		return nil
	}

	if err := model.Update(ctx, submission, values); err != nil {
		return fmt.Errorf("updating submission %d: %w", submission.ID, err)
	}

	return nil
}

// Delete soft-deletes the submission by stamping deleted_at.
func (Submissions) Delete(ctx context.Context, submission *models.Submission) error {
	if err := model.Update(ctx, submission, db.Values{"deleted_at": date.Now(ctx)}); err != nil {
		return fmt.Errorf("deleting submission %d: %w", submission.ID, err)
	}

	return nil
}

func active() *model.Builder[models.Submission] {
	return model.Query[models.Submission]().WhereNull("deleted_at")
}

func allowedSort(column string) string {
	for _, allowed := range SortableColumns {
		if column == allowed {
			return column
		}
	}

	return "created_at"
}
