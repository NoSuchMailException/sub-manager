package model

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
)

type Subscription struct {
	ID          uuid.UUID
	ServiceName string
	Price       int
	UserID      uuid.UUID
	StartDate   time.Time
	EndDate     *time.Time
}

type UpdateSubscriptionParams struct {
	ServiceName *string
	Price       *int
	StartDate   *time.Time
	EndDate     *sql.NullTime
}
