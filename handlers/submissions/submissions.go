// Package submissions adalah controller tipis untuk resource pengajuan:
// validasi lewat requests, otorisasi lewat policies, aturan workflow lewat
// actions, data lewat repository, dan bentuk JSON lewat responses.
package submissions

import (
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/policies"
	"app/requests"
	"app/responses"
	"app/services"
	"app/support/apierror"
)

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[requests.SubmissionFilters]()
	if err != nil {
		return web.Fail(err)
	}

	filter := filters.Filter()
	filter.Page = r.Page(filters.Size())
	if user := models.CurrentUser(r); !user.IsAdmin() {
		filter.OwnerID = &user.ID
	}

	page, err := services.From(r).Submissions.Paginate(r, filter)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(responses.Submissions(page.WithQueryString()))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[requests.StoreSubmission]()
	if err != nil {
		return web.Fail(err)
	}

	submission := form.Submission(models.CurrentUser(r))
	if err := services.From(r).Submissions.Create(r, &submission); err != nil {
		return web.Fail(err)
	}

	return web.Created(item(submission))
}

func Show(r *web.Request) *web.Response {
	submission, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ViewSubmission(&submission)); err != nil {
		return web.Fail(err)
	}

	return web.JSON(item(submission))
}

func Update(r *web.Request) *web.Response {
	submission, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.UpdateSubmission(&submission)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[requests.UpdateSubmission]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.UpdateSubmission(r, services.From(r).Submissions, &submission, form.Changes()); err != nil {
		return web.Fail(err)
	}

	return web.JSON(item(submission))
}

func Destroy(r *web.Request) *web.Response {
	submission, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.DeleteSubmission(r, services.From(r).Submissions, models.CurrentUser(r), &submission); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func find(r *web.Request) (models.Submission, error) {
	id, err := strconv.ParseInt(r.PathValue("submission"), 10, 64)
	if err != nil || id < 1 {
		return models.Submission{}, apierror.ErrSubmissionNotFound
	}

	submission, err := services.From(r).Submissions.Find(r, id)
	if db.IsNotFound(err) {
		return models.Submission{}, apierror.ErrSubmissionNotFound
	}

	return submission, err
}

func item(submission models.Submission) responses.Item[responses.Submission] {
	return responses.Item[responses.Submission]{Data: responses.FromSubmission(submission)}
}
