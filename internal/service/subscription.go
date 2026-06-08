package service

import (
	"context"
	"database/sql"
	"example/sub-manager/internal/model"
	"example/sub-manager/internal/repository"
	"math"
	"time"

	"github.com/google/uuid"
)

type subscriptionService struct {
	repo repository.SubscriptionRepository
}

func NewSubscriptionService(repo repository.SubscriptionRepository) SubscriptionService {
	return &subscriptionService{repo: repo}
}

func (s *subscriptionService) Create(ctx context.Context, req CreateInput) (*model.Subscription, error) {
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

func (s *subscriptionService) Update(ctx context.Context, id uuid.UUID, req UpdateInput) (*model.Subscription, error) {
	var endDateParams *sql.NullTime
	if req.EndDate != nil {
		endDateParams = &sql.NullTime{
			Time:  *req.EndDate,
			Valid: true,
		}

		if req.EndDate.IsZero() {
			endDateParams.Valid = false
		}
	}

	params := model.UpdateSubscriptionParams{
		ServiceName: req.ServiceName,
		Price:       req.Price,
		StartDate:   req.StartDate,
		EndDate:     endDateParams,
	}

	sub, err := s.repo.Update(ctx, id, &params)
	if err != nil {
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
		Limit:       f.Limit,
		Offset:      f.Offset,
	})
}

// TODO: Временный костыль под пагинацию List.
// Перенести расчет Summary на агрегацию в SQL (Postgres), чтобы убрать выкачку всех строк в Go.
func (s *subscriptionService) Summary(ctx context.Context, f SummaryFilter) (int, error) {
	subs, err := s.repo.List(ctx, repository.SubscriptionFilter{
		UserID:      f.UserID,
		ServiceName: f.ServiceName,
		Limit:       math.MaxInt,
		Offset:      0,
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
