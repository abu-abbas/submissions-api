package responses

import (
	"time"

	"go.laravel.com/pagination"

	"app/models"
)

// Item wraps a single resource as {"data": ...}.
type Item[T any] struct {
	Data T `json:"data"`
}

// Collection is one page of resources with its pagination metadata.
type Collection[T any] struct {
	Data  []T   `json:"data"`
	Meta  Meta  `json:"meta"`
	Links Links `json:"links"`
}

type Meta struct {
	CurrentPage int `json:"current_page"`
	PerPage     int `json:"per_page"`
	Total       int `json:"total"`
	LastPage    int `json:"last_page"`
}

type Links struct {
	Next *string `json:"next"`
	Prev *string `json:"prev"`
}

type User struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

type Submission struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	OwnerID     int64     `json:"owner_id"`
	Owner       *User     `json:"owner,omitzero"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Token struct {
	AccessToken string    `json:"access_token"`
	TokenType   string    `json:"token_type"`
	ExpiresAt   time.Time `json:"expires_at"`
	User        User      `json:"user"`
}

// FromUser transposes a user, leaving out its password hash and tokens.
func FromUser(user models.User) User {
	return User{ID: user.ID, Name: user.Name, Email: user.Email, Role: string(user.Role)}
}

// FromSubmission transposes the pengajuans columns into API fields.
func FromSubmission(submission models.Submission) Submission {
	resource := Submission{
		ID:          submission.ID,
		Title:       submission.Judul,
		Description: submission.Deskripsi,
		Status:      StatusName(submission.Status),
		OwnerID:     submission.UserID,
		CreatedAt:   submission.CreatedAt,
		UpdatedAt:   submission.UpdatedAt,
	}
	if submission.User != nil {
		owner := FromUser(*submission.User)
		resource.Owner = &owner
	}

	return resource
}

func FromToken(plain string, token models.AccessToken, user models.User) Token {
	var expiresAt time.Time
	if token.ExpiresAt != nil {
		expiresAt = *token.ExpiresAt
	}

	return Token{AccessToken: plain, TokenType: "Bearer", ExpiresAt: expiresAt, User: FromUser(user)}
}

// Submissions transposes one page of submissions.
func Submissions(page *pagination.Paginator[models.Submission]) Collection[Submission] {
	items := page.Items()
	data := make([]Submission, len(items))
	for i, submission := range items {
		data[i] = FromSubmission(submission)
	}

	return Collection[Submission]{
		Data: data,
		Meta: Meta{
			CurrentPage: page.CurrentPage(),
			PerPage:     page.PerPage(),
			Total:       page.Total(),
			LastPage:    page.LastPage(),
		},
		Links: Links{Next: link(page.NextPageURL()), Prev: link(page.PreviousPageURL())},
	}
}

func link(url string) *string {
	if url == "" {
		return nil
	}

	return &url
}
