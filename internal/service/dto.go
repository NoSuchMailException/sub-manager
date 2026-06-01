package service

import (
	"time"

	"github.com/google/uuid"
)

type CreateSubscriptionDTO struct {
	ServiceName string
	Price       int
	UserID      uuid.UUID
	StartDate   time.Time
	EndDate     *time.Time
}

type UpdateSubscriptionDTO struct {
	ServiceName string
	Price       int
	StartDate   time.Time
	EndDate     *time.Time
}

type ListFilter struct {
	UserID      *uuid.UUID
	ServiceName *string
}

type SummaryFilter struct {
	From        time.Time
	To          time.Time
	UserID      *uuid.UUID
	ServiceName *string
}
