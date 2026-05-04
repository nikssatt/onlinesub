package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"onlinesub/internal/model"
)

var ErrNotFound = errors.New("subscription not found")

type Filter struct {
	UserID      *uuid.UUID
	ServiceName string
	Limit       int
	Offset      int
}

type Postgres struct {
	pool *pgxpool.Pool
}

func NewPostgres(pool *pgxpool.Pool) *Postgres {
	return &Postgres{pool: pool}
}

func (r *Postgres) Create(ctx context.Context, sub *model.Subscription) error {
	const query = `
		INSERT INTO subscriptions (service_name, price, user_id, start_date, end_date)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at`
	return r.pool.QueryRow(ctx, query, sub.ServiceName, sub.Price, sub.UserID, sub.StartDate, sub.EndDate).
		Scan(&sub.ID, &sub.CreatedAt, &sub.UpdatedAt)
}

func (r *Postgres) Get(ctx context.Context, id uuid.UUID) (model.Subscription, error) {
	const query = `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions
		WHERE id = $1`
	return scanOne(r.pool.QueryRow(ctx, query, id))
}

func (r *Postgres) List(ctx context.Context, filter Filter) ([]model.Subscription, error) {
	query, args := buildListQuery(filter, false)
	return r.query(ctx, query, args...)
}

func (r *Postgres) ListOverlapping(ctx context.Context, from, to time.Time, filter Filter) ([]model.Subscription, error) {
	query, args := buildListQuery(filter, true)
	args = append(args, to, from)
	query += fmt.Sprintf(" AND start_date <= $%d AND (end_date IS NULL OR end_date >= $%d)", len(args)-1, len(args))
	query += " ORDER BY service_name, start_date, id"
	return r.query(ctx, query, args...)
}

func (r *Postgres) Update(ctx context.Context, sub *model.Subscription) error {
	const query = `
		UPDATE subscriptions
		SET service_name = $2,
		    price = $3,
		    user_id = $4,
		    start_date = $5,
		    end_date = $6,
		    updated_at = now()
		WHERE id = $1
		RETURNING created_at, updated_at`
	err := r.pool.QueryRow(ctx, query, sub.ID, sub.ServiceName, sub.Price, sub.UserID, sub.StartDate, sub.EndDate).
		Scan(&sub.CreatedAt, &sub.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

func (r *Postgres) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM subscriptions WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Postgres) query(ctx context.Context, query string, args ...any) ([]model.Subscription, error) {
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]model.Subscription, 0)
	for rows.Next() {
		sub, err := scanRow(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, sub)
	}
	return items, rows.Err()
}

func buildListQuery(filter Filter, skipPaging bool) (string, []any) {
	var b strings.Builder
	b.WriteString(`
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions
		WHERE 1 = 1`)

	args := make([]any, 0, 4)
	if filter.UserID != nil {
		args = append(args, *filter.UserID)
		b.WriteString(fmt.Sprintf(" AND user_id = $%d", len(args)))
	}
	if filter.ServiceName != "" {
		args = append(args, filter.ServiceName)
		b.WriteString(fmt.Sprintf(" AND service_name = $%d", len(args)))
	}
	if !skipPaging {
		b.WriteString(" ORDER BY created_at DESC, id DESC")
		args = append(args, filter.Limit)
		b.WriteString(fmt.Sprintf(" LIMIT $%d", len(args)))
		args = append(args, filter.Offset)
		b.WriteString(fmt.Sprintf(" OFFSET $%d", len(args)))
	}
	return b.String(), args
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanOne(row rowScanner) (model.Subscription, error) {
	sub, err := scan(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Subscription{}, ErrNotFound
	}
	return sub, err
}

func scanRow(row rowScanner) (model.Subscription, error) {
	return scan(row)
}

func scan(row rowScanner) (model.Subscription, error) {
	var sub model.Subscription
	err := row.Scan(
		&sub.ID,
		&sub.ServiceName,
		&sub.Price,
		&sub.UserID,
		&sub.StartDate,
		&sub.EndDate,
		&sub.CreatedAt,
		&sub.UpdatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			return model.Subscription{}, fmt.Errorf("postgres error %s: %w", pgErr.Code, err)
		}
		return model.Subscription{}, err
	}
	sub.StartDate = model.MonthStart(sub.StartDate)
	if sub.EndDate != nil {
		end := model.MonthStart(*sub.EndDate)
		sub.EndDate = &end
	}
	return sub, nil
}
