package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// login logs the user in through the API and returns a client that sends the
// issued bearer token.
func login(t *testing.T, client *laraveltest.Client, user models.User) *laraveltest.Client {
	t.Helper()

	type tokenResponse struct {
		Data struct {
			AccessToken string `json:"access_token"`
		} `json:"data"`
	}

	body := client.PostJSON("/api/login", map[string]any{
		"email":    user.Email,
		"password": "password",
	}).AssertOK().JSON[tokenResponse]()

	return client.WithToken(body.Data.AccessToken)
}

func newUser(client *laraveltest.Client) models.User {
	return client.Create(factories.User)
}

func newAdmin(client *laraveltest.Client) models.User {
	return client.Create(factories.User.State(factories.Admin))
}

func newClient(t *testing.T) *laraveltest.Client {
	return tests.New(t)
}
