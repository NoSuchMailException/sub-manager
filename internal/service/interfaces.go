package service

import (
	"context"
	"example/sub-manager/internal/model"

	"github.com/google/uuid"
)

type SubscriptionService interface {
	Create(ctx context.Context, req CreateSubscriptionDTO) (*model.Subscription, error)
	Get(ctx context.Context, id uuid.UUID) (*model.Subscription, error)
	Update(ctx context.Context, id uuid.UUID, req UpdateSubscriptionDTO) (*model.Subscription, error)
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, f ListFilter) ([]model.Subscription, error)
	Summary(ctx context.Context, f SummaryFilter) (int, error)
}
