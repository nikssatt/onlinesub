package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"onlinesub/internal/model"
	"onlinesub/internal/repository"
	"onlinesub/internal/service"
)

func TestCreateRejectsInvalidPayload(t *testing.T) {
	t.Parallel()

	router := NewRouter(NewHandler(service.New(handlerFakeRepo{}, slog.Default()), slog.Default()), slog.Default())
	request := httptest.NewRequest(http.MethodPost, "/api/v1/subscriptions", strings.NewReader(`{
		"service_name": "",
		"price": 400,
		"user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
		"start_date": "07-2025"
	}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", response.Code)
	}
	if !strings.Contains(response.Body.String(), "service_name is required") {
		t.Fatalf("unexpected response body: %s", response.Body.String())
	}
}

func TestTotalReturnsCalculatedCost(t *testing.T) {
	t.Parallel()

	userID := uuid.MustParse("60601fee-2bf1-4721-ae6f-7636e79a0cba")
	start, _ := model.ParseMonth("07-2025")
	end, _ := model.ParseMonth("08-2025")
	repo := handlerFakeRepo{
		overlap: []model.Subscription{
			{ID: uuid.New(), ServiceName: "Yandex Plus", Price: 400, UserID: userID, StartDate: start, EndDate: &end},
		},
	}
	router := NewRouter(NewHandler(service.New(repo, slog.Default()), slog.Default()), slog.Default())
	request := httptest.NewRequest(http.MethodGet, "/api/v1/subscriptions/total?from=07-2025&to=09-2025", nil)
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", response.Code)
	}
	if !strings.Contains(response.Body.String(), `"total":800`) {
		t.Fatalf("unexpected response body: %s", response.Body.String())
	}
}

type handlerFakeRepo struct {
	overlap []model.Subscription
}

func (f handlerFakeRepo) Create(_ context.Context, sub *model.Subscription) error {
	sub.ID = uuid.New()
	sub.CreatedAt = time.Now()
	sub.UpdatedAt = sub.CreatedAt
	return nil
}

func (f handlerFakeRepo) Get(context.Context, uuid.UUID) (model.Subscription, error) {
	return model.Subscription{}, repository.ErrNotFound
}

func (f handlerFakeRepo) List(context.Context, repository.Filter) ([]model.Subscription, error) {
	return nil, nil
}

func (f handlerFakeRepo) ListOverlapping(context.Context, time.Time, time.Time, repository.Filter) ([]model.Subscription, error) {
	return f.overlap, nil
}

func (f handlerFakeRepo) Update(context.Context, *model.Subscription) error {
	return nil
}

func (f handlerFakeRepo) Delete(context.Context, uuid.UUID) error {
	return nil
}
