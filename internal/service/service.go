package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"

	"onlinesub/internal/model"
	"onlinesub/internal/repository"
)

var (
	ErrValidation = errors.New("validation error")
	ErrNotFound   = errors.New("subscription not found")
)

type Repository interface {
	Create(context.Context, *model.Subscription) error
	Get(context.Context, uuid.UUID) (model.Subscription, error)
	List(context.Context, repository.Filter) ([]model.Subscription, error)
	ListOverlapping(context.Context, time.Time, time.Time, repository.Filter) ([]model.Subscription, error)
	Update(context.Context, *model.Subscription) error
	Delete(context.Context, uuid.UUID) error
}

type Service struct {
	repo   Repository
	logger *slog.Logger
}

type SubscriptionInput struct {
	ServiceName string
	Price       int
	UserID      string
	StartDate   string
	EndDate     *string
}

type ListInput struct {
	UserID      string
	ServiceName string
	Limit       int
	Offset      int
}

type TotalInput struct {
	From        string
	To          string
	UserID      string
	ServiceName string
}

type TotalResult struct {
	Total int `json:"total"`
}

func New(repo Repository, logger *slog.Logger) *Service {
	return &Service{repo: repo, logger: logger}
}

func (s *Service) Create(ctx context.Context, input SubscriptionInput) (model.Subscription, error) {
	sub, err := validateSubscriptionInput(input)
	if err != nil {
		return model.Subscription{}, err
	}
	if err := s.repo.Create(ctx, &sub); err != nil {
		return model.Subscription{}, err
	}
	s.logger.Info("subscription created", "id", sub.ID.String(), "user_id", sub.UserID.String())
	return sub, nil
}

func (s *Service) Get(ctx context.Context, id string) (model.Subscription, error) {
	subID, err := parseUUID("id", id)
	if err != nil {
		return model.Subscription{}, err
	}
	sub, err := s.repo.Get(ctx, subID)
	if errors.Is(err, repository.ErrNotFound) {
		return model.Subscription{}, ErrNotFound
	}
	return sub, err
}

func (s *Service) List(ctx context.Context, input ListInput) ([]model.Subscription, error) {
	filter, err := validateListInput(input)
	if err != nil {
		return nil, err
	}
	return s.repo.List(ctx, filter)
}

func (s *Service) Update(ctx context.Context, id string, input SubscriptionInput) (model.Subscription, error) {
	subID, err := parseUUID("id", id)
	if err != nil {
		return model.Subscription{}, err
	}
	sub, err := validateSubscriptionInput(input)
	if err != nil {
		return model.Subscription{}, err
	}
	sub.ID = subID
	if err := s.repo.Update(ctx, &sub); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return model.Subscription{}, ErrNotFound
		}
		return model.Subscription{}, err
	}
	s.logger.Info("subscription updated", "id", sub.ID.String(), "user_id", sub.UserID.String())
	return sub, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	subID, err := parseUUID("id", id)
	if err != nil {
		return err
	}
	if err := s.repo.Delete(ctx, subID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrNotFound
		}
		return err
	}
	s.logger.Info("subscription deleted", "id", subID.String())
	return nil
}

func (s *Service) Total(ctx context.Context, input TotalInput) (TotalResult, error) {
	from, err := model.ParseMonth(input.From)
	if err != nil {
		return TotalResult{}, validation("from %v", err)
	}
	to, err := model.ParseMonth(input.To)
	if err != nil {
		return TotalResult{}, validation("to %v", err)
	}
	if to.Before(from) {
		return TotalResult{}, validation("to must be greater than or equal to from")
	}

	filter, err := validateListInput(ListInput{
		UserID:      input.UserID,
		ServiceName: input.ServiceName,
		Limit:       100,
	})
	if err != nil {
		return TotalResult{}, err
	}

	items, err := s.repo.ListOverlapping(ctx, from, to, filter)
	if err != nil {
		return TotalResult{}, err
	}

	total := 0
	for _, sub := range items {
		total += subscriptionCostInPeriod(sub, from, to)
	}
	return TotalResult{Total: total}, nil
}

func validateSubscriptionInput(input SubscriptionInput) (model.Subscription, error) {
	serviceName := strings.TrimSpace(input.ServiceName)
	if serviceName == "" {
		return model.Subscription{}, validation("service_name is required")
	}
	if input.Price <= 0 {
		return model.Subscription{}, validation("price must be greater than 0")
	}
	userID, err := parseUUID("user_id", input.UserID)
	if err != nil {
		return model.Subscription{}, err
	}
	start, err := model.ParseMonth(input.StartDate)
	if err != nil {
		return model.Subscription{}, validation("start_date %v", err)
	}

	var end *time.Time
	if input.EndDate != nil {
		value := strings.TrimSpace(*input.EndDate)
		if value != "" {
			parsed, err := model.ParseMonth(value)
			if err != nil {
				return model.Subscription{}, validation("end_date %v", err)
			}
			if parsed.Before(start) {
				return model.Subscription{}, validation("end_date must be greater than or equal to start_date")
			}
			end = &parsed
		}
	}

	return model.Subscription{
		ServiceName: serviceName,
		Price:       input.Price,
		UserID:      userID,
		StartDate:   start,
		EndDate:     end,
	}, nil
}

func validateListInput(input ListInput) (repository.Filter, error) {
	limit := input.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}
	if input.Offset < 0 {
		return repository.Filter{}, validation("offset must be greater than or equal to 0")
	}

	var userID *uuid.UUID
	if strings.TrimSpace(input.UserID) != "" {
		parsed, err := parseUUID("user_id", input.UserID)
		if err != nil {
			return repository.Filter{}, err
		}
		userID = &parsed
	}

	return repository.Filter{
		UserID:      userID,
		ServiceName: strings.TrimSpace(input.ServiceName),
		Limit:       limit,
		Offset:      input.Offset,
	}, nil
}

func subscriptionCostInPeriod(sub model.Subscription, from, to time.Time) int {
	start := maxMonth(sub.StartDate, from)
	end := to
	if sub.EndDate != nil && sub.EndDate.Before(end) {
		end = *sub.EndDate
	}
	months := model.MonthsInclusive(start, end)
	return sub.Price * months
}

func maxMonth(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

func parseUUID(field, value string) (uuid.UUID, error) {
	parsed, err := uuid.Parse(strings.TrimSpace(value))
	if err != nil {
		return uuid.Nil, validation("%s must be a valid UUID", field)
	}
	return parsed, nil
}

func validation(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrValidation, fmt.Sprintf(format, args...))
}
