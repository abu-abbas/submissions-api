package feature_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"

	"go.laravel.com/pagination"
	"go.laravel.com/web"
	"go.laravel.com/webtest"

	"app/models"
	"app/repositories"
	"app/services"
	"app/tests"
)

var errDatabaseDown = errors.New("database is down: /var/data/app.sqlite locked")

// brokenSubmissions fails every call, standing in for a database outage.
type brokenSubmissions struct{}

func (brokenSubmissions) Paginate(context.Context, repositories.SubmissionFilter) (*pagination.Paginator[models.Submission], error) {
	return nil, errDatabaseDown
}

func (brokenSubmissions) Find(context.Context, int64) (models.Submission, error) {
	return models.Submission{}, errDatabaseDown
}

func (brokenSubmissions) Create(context.Context, *models.Submission) error { return errDatabaseDown }

func (brokenSubmissions) Update(context.Context, *models.Submission, repositories.SubmissionChanges) error {
	return errDatabaseDown
}

func (brokenSubmissions) Delete(context.Context, *models.Submission) error { return errDatabaseDown }

func TestServerFailuresAreReportedWithoutLeakingDetails(t *testing.T) {
	client := tests.New(t)
	user := newUser(client)
	services.From(client.Context()).Submissions = brokenSubmissions{}

	client.ActingAs(&user).GetJSON("/api/submissions").
		AssertInternalServerError().
		AssertReported(errDatabaseDown).
		AssertDontSee("app.sqlite").
		AssertJSONMatches(func(j *webtest.JSON) {
			j.Equals("message", "Server Error").Equals("error_code", "SERVER_ERROR").Has("request_id")
		})
}

// syncBuffer collects log lines written from request goroutines.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.buf.Write(p)
}

func (b *syncBuffer) lines(t *testing.T) []map[string]any {
	b.mu.Lock()
	defer b.mu.Unlock()

	var lines []map[string]any
	for line := range strings.SplitSeq(strings.TrimSpace(b.buf.String()), "\n") {
		if line == "" {
			continue
		}
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("log line isn't JSON: %s", line)
		}
		lines = append(lines, entry)
	}

	return lines
}

func TestFailedRequestsAreLoggedWithTheirContext(t *testing.T) {
	// The served application installs its logger as slog's default, so the
	// test does the same with a JSON handler it can read back...
	logs := &syncBuffer{}
	previous := slog.Default()
	slog.SetDefault(slog.New(web.LogHandler(slog.NewJSONHandler(logs, nil))))
	t.Cleanup(func() { slog.SetDefault(previous) })

	client := tests.New(t)
	user := newUser(client)
	authed := login(t, client, user)

	response := authed.GetJSON("/api/submissions/999999").AssertNotFound()
	requestID := response.Header.Get("X-Request-Id")

	for _, entry := range logs.lines(t) {
		if entry["msg"] != "Request failed." || entry["request_id"] != requestID {
			continue
		}
		if entry["error_code"] != "NOT_FOUND" || entry["endpoint"] != "GET /api/submissions/999999" {
			t.Errorf("unexpected fields: %v", entry)
		}
		if entry["user_id"] != float64(user.ID) {
			t.Errorf("user_id = %v, want %d", entry["user_id"], user.ID)
		}
		return
	}

	t.Fatalf("no log line for request %s in %v", requestID, logs.lines(t))
}
