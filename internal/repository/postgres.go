package repository

import (
	"context"
	"errors"
	"example/sub-manager/internal/apperrors"
	"example/sub-manager/internal/model"
	"fmt"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type subscriptionRepo struct {
	db *pgxpool.Pool
}

func NewSubscriptionRepo(db *pgxpool.Pool) SubscriptionRepository {
	return &subscriptionRepo{db: db}
}

func (r *subscriptionRepo) Create(ctx context.Context, s *model.Subscription) error {
	query := `
		INSERT INTO subscriptions (id, service_name, price, user_id, start_date, end_date)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err := r.db.Exec(ctx, query,
		s.ID,
		s.ServiceName,
		s.Price,
		s.UserID,
		s.StartDate,
		s.EndDate,
	)
	return err
}

func (r *subscriptionRepo) GetByID(ctx context.Context, id uuid.UUID) (*model.Subscription, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date
		FROM subscriptions
		WHERE id = $1
	`
	row := r.db.QueryRow(ctx, query, id)

	var s model.Subscription
	err := row.Scan(
		&s.ID,
		&s.ServiceName,
		&s.Price,
		&s.UserID,
		&s.StartDate,
		&s.EndDate,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.ErrSubscriptionNotFound
		}
		return nil, err
	}

	return &s, nil
}

func (r *subscriptionRepo) Update(ctx context.Context, id uuid.UUID, p *model.UpdateSubscriptionParams) (*model.Subscription, error) {
	setValue := make([]string, 0)
	args := make([]any, 0)
	argID := 1

	if p.ServiceName != nil {
		setValue = append(setValue, fmt.Sprintf("service_name = $%d", argID))
		args = append(args, *p.ServiceName)
		argID++
	}

	if p.Price != nil {
		setValue = append(setValue, fmt.Sprintf("price = $%d", argID))
		args = append(args, *p.Price)
		argID++
	}

	if p.StartDate != nil {
		setValue = append(setValue, fmt.Sprintf("start_date = $%d", argID))
		args = append(args, *p.StartDate)
		argID++
	}

	if p.EndDate != nil {
		setValue = append(setValue, fmt.Sprintf("end_date = $%d", argID))
		if p.EndDate.Valid {
			args = append(args, *p.EndDate)
		} else {
			args = append(args, nil)
		}
		argID++
	}

	if argID == 1 {
		return r.GetByID(ctx, id)
	}

	query := fmt.Sprintf("UPDATE subscriptions SET %s WHERE id = $%d RETURNING id, service_name, price, user_id, start_date, end_date",
		strings.Join(setValue, ", "), argID)

	args = append(args, id)

	var sub model.Subscription
	err := r.db.QueryRow(ctx, query, args...).Scan(
		&sub.ID,
		&sub.ServiceName,
		&sub.Price,
		&sub.UserID,
		&sub.StartDate,
		&sub.EndDate,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.ErrSubscriptionNotFound
		}
		return nil, err
	}

	return &sub, nil
}

func (r *subscriptionRepo) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM subscriptions WHERE id = $1`

	cmd, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if cmd.RowsAffected() == 0 {
		return apperrors.ErrSubscriptionNotFound
	}

	return nil
}

func (r *subscriptionRepo) List(ctx context.Context, f model.SubscriptionFilter) ([]model.Subscription, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date
		FROM subscriptions
		WHERE 1=1
	`
	args := []any{}
	idx := 1

	if f.UserID != nil {
		query += " AND user_id = $" + strconv.Itoa(idx)
		args = append(args, *f.UserID)
		idx++
	}

	if f.ServiceName != nil {
		query += " AND service_name = $" + strconv.Itoa(idx)
		args = append(args, *f.ServiceName)
		idx++
	}

	query += fmt.Sprintf(" LIMIT $%d OFFSET $%d", idx, idx+1)
	args = append(args, f.Limit)
	args = append(args, f.Offset)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	subs := make([]model.Subscription, 0, f.Limit)

	for rows.Next() {
		var s model.Subscription
		err := rows.Scan(
			&s.ID,
			&s.ServiceName,
			&s.Price,
			&s.UserID,
			&s.StartDate,
			&s.EndDate,
		)
		if err != nil {
			return nil, err
		}
		subs = append(subs, s)
	}

	return subs, nil
}

func (r *subscriptionRepo) Summary(ctx context.Context, f model.SummaryFilter) (int, error) {
	query := `
	SELECT COALESCE(SUM(
			(EXTRACT(year FROM AGE(LEAST(COALESCE(end_date, $2), $2), GREATEST(start_date, $1))) * 12 +
			 EXTRACT(month FROM AGE(LEAST(COALESCE(end_date, $2), $2), GREATEST(start_date, $1))) + 1) * price
		), 0) as total
		FROM subscriptions
		WHERE 1=1
	`
	args := []any{f.From, f.To}
	idx := 3

	if f.UserID != nil {
		query += " AND user_id = $" + strconv.Itoa(idx)
		args = append(args, *f.UserID)
		idx++
	}

	if f.ServiceName != nil {
		query += " AND service_name = $" + strconv.Itoa(idx)
		args = append(args, *f.ServiceName)
		idx++
	}

	var total float64
	err := r.db.QueryRow(ctx, query, args...).Scan(&total)
	if err != nil {
		return 0, err
	}

	return int(total), nil
}
