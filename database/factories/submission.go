package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// Submission makes a draft submission for a new user, unless For gives one.
var Submission = factory.New(func(fake *factory.Faker) models.Submission {
	return models.Submission{
		Judul:     fake.Sentence(),
		Deskripsi: fake.Paragraph(),
		Status:    models.StatusDraft,
	}
}).For(User)

func Submitted(_ *factory.Faker, submission *models.Submission) {
	submission.Status = models.StatusSubmitted
}

func Approved(_ *factory.Faker, submission *models.Submission) {
	submission.Status = models.StatusApproved
}

func Rejected(_ *factory.Faker, submission *models.Submission) {
	submission.Status = models.StatusRejected
}
