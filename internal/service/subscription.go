package service

import (
	"context"
	"database/sql"
	"example/sub-manager/internal/model"
	"example/sub-manager/internal/repository"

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
	return s.repo.List(ctx, model.SubscriptionFilter{
		UserID:      f.UserID,
		ServiceName: f.ServiceName,
		Limit:       f.Limit,
		Offset:      f.Offset,
	})
}

func (s *subscriptionService) Summary(ctx context.Context, f SummaryFilter) (int, error) {
	total, err := s.repo.Summary(ctx, model.SummaryFilter{
		From:        f.From,
		To:          f.To,
		UserID:      f.UserID,
		ServiceName: f.ServiceName,
	})
	if err != nil {
		return 0, err
	}

	return total, nil
}
