package service

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"

	"onlinesub/internal/model"
	"onlinesub/internal/repository"
)

func TestCreateValidation(t *testing.T) {
	t.Parallel()

	svc := New(fakeRepo{}, slog.Default())
	_, err := svc.Create(context.Background(), SubscriptionInput{
		ServiceName: "",
		Price:       400,
		UserID:      uuid.NewString(),
		StartDate:   "07-2025",
	})
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("expected validation error, got %v", err)
	}
}

func TestTotalCountsSubscriptionMonthsInPeriod(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	start, _ := model.ParseMonth("06-2025")
	end, _ := model.ParseMonth("08-2025")
	activeStart, _ := model.ParseMonth("08-2025")

	repo := fakeRepo{
		overlap: []model.Subscription{
			{ServiceName: "Yandex Plus", Price: 400, UserID: userID, StartDate: start, EndDate: &end},
			{ServiceName: "VK Music", Price: 200, UserID: userID, StartDate: activeStart},
		},
	}
	svc := New(repo, slog.Default())

	got, err := svc.Total(context.Background(), TotalInput{
		From:   "07-2025",
		To:     "09-2025",
		UserID: userID.String(),
	})
	if err != nil {
		t.Fatalf("Total returned error: %v", err)
	}
	if got.Total != 1200 {
		t.Fatalf("expected 1200, got %d", got.Total)
	}
}

type fakeRepo struct {
	overlap []model.Subscription
}

func (f fakeRepo) Create(context.Context, *model.Subscription) error {
	return nil
}

func (f fakeRepo) Get(context.Context, uuid.UUID) (model.Subscription, error) {
	return model.Subscription{}, repository.ErrNotFound
}

func (f fakeRepo) List(context.Context, repository.Filter) ([]model.Subscription, error) {
	return nil, nil
}

func (f fakeRepo) ListOverlapping(context.Context, time.Time, time.Time, repository.Filter) ([]model.Subscription, error) {
	return f.overlap, nil
}

func (f fakeRepo) Update(context.Context, *model.Subscription) error {
	return nil
}

func (f fakeRepo) Delete(context.Context, uuid.UUID) error {
	return nil
}
