package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"subscription-aggregator/internal/config"
	"subscription-aggregator/internal/domain"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

type SubscriptionRepository struct {
	db *sql.DB
}

func NewPostgresRepository(cfg config.DBConfig) (*SubscriptionRepository, error) {
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.Name, cfg.SSLMode)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	return &SubscriptionRepository{db: db}, nil
}

func (r *SubscriptionRepository) Close() error {
	return r.db.Close()
}

func (r *SubscriptionRepository) Create(sub *domain.Subscription) error {
	query := `INSERT INTO subscriptions (id, service_name, price, user_id, start_date, end_date) 
              VALUES ($1, $2, $3, $4, $5, $6)`

	var endDate interface{} = nil
	if sub.EndDate != nil {
		endDate = sub.EndDate.Time()
	}

	_, err := r.db.Exec(query, sub.ID, sub.ServiceName, sub.Price, sub.UserID, sub.StartDate.Time(), endDate)
	return err
}

func (r *SubscriptionRepository) GetByID(id uuid.UUID) (*domain.Subscription, error) {
	query := `SELECT id, service_name, price, user_id, start_date, end_date FROM subscriptions WHERE id = $1`
	row := r.db.QueryRow(query, id)

	var sub domain.Subscription
	var start, end sql.NullTime

	err := row.Scan(&sub.ID, &sub.ServiceName, &sub.Price, &sub.UserID, &start, &end)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	sub.StartDate = domain.CustomMonthYear(start.Time)
	if end.Valid {
		t := domain.CustomMonthYear(end.Time)
		sub.EndDate = &t
	}

	return &sub, nil
}

func (r *SubscriptionRepository) Update(sub *domain.Subscription) error {
	query := `UPDATE subscriptions SET service_name=$1, price=$2, user_id=$3, start_date=$4, end_date=$5 WHERE id=$6`

	var endDate interface{} = nil
	if sub.EndDate != nil {
		endDate = sub.EndDate.Time()
	}

	res, err := r.db.Exec(query, sub.ServiceName, sub.Price, sub.UserID, sub.StartDate.Time(), endDate, sub.ID)
	if err != nil {
		return err
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *SubscriptionRepository) Delete(id uuid.UUID) error {
	query := `DELETE FROM subscriptions WHERE id = $1`
	res, err := r.db.Exec(query, id)
	if err != nil {
		return err
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *SubscriptionRepository) List() ([]domain.Subscription, error) {
	query := `SELECT id, service_name, price, user_id, start_date, end_date FROM subscriptions`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subs []domain.Subscription
	for rows.Next() {
		var sub domain.Subscription
		var start, end sql.NullTime
		if err := rows.Scan(&sub.ID, &sub.ServiceName, &sub.Price, &sub.UserID, &start, &end); err != nil {
			return nil, err
		}
		sub.StartDate = domain.CustomMonthYear(start.Time)
		if end.Valid {
			t := domain.CustomMonthYear(end.Time)
			sub.EndDate = &t
		}
		subs = append(subs, sub)
	}
	return subs, nil
}

func (r *SubscriptionRepository) CalculateTotalCost(filter domain.Filter) (int, error) {
	query := `SELECT COALESCE(SUM(price), 0) FROM subscriptions WHERE start_date >= $1 AND start_date <= $2`
	args := []interface{}{filter.StartDate, filter.EndDate}
	placeholderIdx := 3

	if filter.UserID != nil {
		query += fmt.Sprintf(" AND user_id = $%d", placeholderIdx)
		args = append(args, *filter.UserID)
		placeholderIdx++
	}

	if filter.ServiceName != nil {
		query += fmt.Sprintf(" AND service_name = $%d", placeholderIdx)
		args = append(args, *filter.ServiceName)
	}

	var total int
	err := r.db.QueryRow(query, args...).Scan(&total)
	return total, err
}
