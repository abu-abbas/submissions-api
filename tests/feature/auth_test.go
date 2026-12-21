package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/repositories"
	"app/tests"
)

func TestUsersCanLogInAndReceiveAToken(t *testing.T) {
	client := newClient(t)
	user := newUser(client)

	response := client.PostJSON("/api/login", map[string]any{
		"email":       user.Email,
		"password":    "password",
		"device_name": "postman",
	}).AssertOK().
		AssertHeader("Cache-Control", "no-store").
		AssertJSONMatches(func(j *webtest.JSON) {
			j.Scope("data", func(data *webtest.JSON) {
				data.Where("access_token", func(token string) bool { return len(token) > 40 }).
					Equals("token_type", "Bearer").
					Has("expires_at").
					Scope("user", func(u *webtest.JSON) {
						u.Equals("id", user.ID).Has("name").Equals("email", user.Email).Equals("role", "user").Missing("password")
					})
			})
		})

	type tokenResponse struct {
		Data struct {
			AccessToken string `json:"access_token"`
		} `json:"data"`
	}
	token := response.JSON[tokenResponse]().Data.AccessToken

	client.AssertDatabaseHas("personal_access_tokens", db.Values{
		"user_id":    user.ID,
		"name":       "postman",
		"token_hash": repositories.HashToken(token),
	})
	client.AssertDatabaseMissing("personal_access_tokens", db.Values{"token_hash": token})

	client.WithToken(token).GetJSON("/api/user").AssertOK().AssertJSONPath("data.id", user.ID)
}

func TestLoginRejectsWrongCredentials(t *testing.T) {
	client := newClient(t)
	user := newUser(client)

	client.PostJSON("/api/login", map[string]any{"email": user.Email, "password": "wrong-password"}).
		AssertUnauthorized().
		AssertJSONPath("error_code", "INVALID_CREDENTIALS")

	client.PostJSON("/api/login", map[string]any{"email": "nobody@example.com", "password": "password"}).
		AssertUnauthorized().
		AssertJSONPath("error_code", "INVALID_CREDENTIALS")

	client.AssertDatabaseEmpty("personal_access_tokens")
}

func TestLoginValidatesItsInput(t *testing.T) {
	client := newClient(t)

	client.PostJSON("/api/login", map[string]any{"email": "not-an-email"}).
		AssertUnprocessable().
		AssertInvalid("email", "password").
		AssertJSONPath("error_code", "VALIDATION_FAILED")
}

func TestLoginIsThrottledAfterRepeatedFailures(t *testing.T) {
	client := newClient(t)
	user := newUser(client)

	for range 5 {
		client.PostJSON("/api/login", map[string]any{"email": user.Email, "password": "wrong-password"}).
			AssertUnauthorized()
	}

	client.PostJSON("/api/login", map[string]any{"email": user.Email, "password": "password"}).
		AssertTooManyRequests().
		AssertJSONPath("error_code", "TOO_MANY_REQUESTS")

	client.Travel(2 * time.Minute)

	client.PostJSON("/api/login", map[string]any{"email": user.Email, "password": "password"}).AssertOK()
}

func TestProtectedEndpointsRequireAToken(t *testing.T) {
	client := newClient(t)

	client.GetJSON("/api/submissions").AssertUnauthorized().AssertJSONPath("error_code", "UNAUTHENTICATED")
	client.WithToken("sapi_invalid").GetJSON("/api/submissions").AssertUnauthorized()
	client.WithToken("not-even-our-format").GetJSON("/api/user").AssertUnauthorized()
}

func TestLogoutRevokesTheCurrentToken(t *testing.T) {
	client := newClient(t)
	user := newUser(client)
	authed := login(t, client, user)

	authed.PostJSON("/api/logout", nil).AssertNoContent()

	authed.GetJSON("/api/user").AssertUnauthorized()
	client.AssertDatabaseEmpty("personal_access_tokens")
}

func TestExpiredTokensAreRejected(t *testing.T) {
	client := newClient(t)
	user := newUser(client)
	authed := login(t, client, user)

	authed.GetJSON("/api/user").AssertOK()

	client.Travel(25 * time.Hour)

	authed.GetJSON("/api/user").AssertUnauthorized()
}

func TestAPIRequestsAreThrottledPerUser(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"API_RATE_LIMIT_PER_MINUTE": "2"}))
	user := newUser(client)
	other := newUser(client)

	client.ActingAs(&user).GetJSON("/api/user").AssertOK()
	client.ActingAs(&user).GetJSON("/api/user").AssertOK()
	client.ActingAs(&user).GetJSON("/api/user").
		AssertTooManyRequests().
		AssertHeaderPresent("Retry-After").
		AssertJSONPath("error_code", "TOO_MANY_REQUESTS")

	client.ActingAs(&other).GetJSON("/api/user").AssertOK()
}
