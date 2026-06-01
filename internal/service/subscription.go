package service

import (
	"context"
	"example/sub-manager/internal/model"
	"example/sub-manager/internal/repository"
	"time"

	"github.com/google/uuid"
)

type subscriptionService struct {
	repo repository.SubscriptionRepository
}

func NewSubscriptionService(repo repository.SubscriptionRepository) SubscriptionService {
	return &subscriptionService{repo: repo}
}

func (s *subscriptionService) Create(ctx context.Context, req CreateSubscriptionDTO) (*model.Subscription, error) {
	sub := &model.Subscription{
		ID:          uuid.New(),
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      req.UserID,
		StartDate:   req.StartDate,
		EndDate:     req.EndDate,
	}

	if err := s.repo.Create(ctx, sub); err != nil {
		return nil, err
	}

	return sub, nil
}

func (s *subscriptionService) Get(ctx context.Context, id uuid.UUID) (*model.Subscription, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *subscriptionService) Update(ctx context.Context, id uuid.UUID, req UpdateSubscriptionDTO) (*model.Subscription, error) {
	sub, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	sub.ServiceName = req.ServiceName
	sub.Price = req.Price
	sub.StartDate = req.StartDate
	sub.EndDate = req.EndDate

	if err := s.repo.Update(ctx, sub); err != nil {
		return nil, err
	}

	return sub, nil
}

func (s *subscriptionService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

func (s *subscriptionService) List(ctx context.Context, f ListFilter) ([]model.Subscription, error) {
	return s.repo.List(ctx, repository.SubscriptionFilter{
		UserID:      f.UserID,
		ServiceName: f.ServiceName,
	})
}

func (s *subscriptionService) Summary(ctx context.Context, f SummaryFilter) (int, error) {
	subs, err := s.repo.List(ctx, repository.SubscriptionFilter{
		UserID:      f.UserID,
		ServiceName: f.ServiceName,
	})
	if err != nil {
		return 0, err
	}

	total := 0

	for _, sub := range subs {
		start := sub.StartDate
		end := sub.EndDate
		if end == nil {
			end = &f.To
		}

		if end.Before(f.From) || start.After(f.To) {
			continue
		}

		month := countMonth(maxDate(start, f.From), minDate(*end, f.To))
		total += month * sub.Price
	}

	return total, nil
}

func minDate(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}

func maxDate(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

func countMonth(start, end time.Time) int {
	startYear, startMonth, startDay := start.Date()
	endYear, endMonth, endDay := end.Date()

	yearDiff := endYear - startYear
	monthDiff := int(endMonth) - int(startMonth)

	totalMonth := (yearDiff * 12) + monthDiff

	if endDay > startDay {
		totalMonth++
	}

	if totalMonth < 1 {
		return 1
	}

	return totalMonth
}
