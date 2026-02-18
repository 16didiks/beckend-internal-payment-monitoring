package repository

import (
	"context"
	"database/sql"

	"github.com/durianpay/fullstack-boilerplate/internal/module/payment/entity"
)

type PaymentRepository struct {
	db *sql.DB
}

func NewPaymentRepository(db *sql.DB) *PaymentRepository {
	return &PaymentRepository{
		db: db,
	}
}

func (r *PaymentRepository) GetPayments(
	ctx context.Context,
	status string,
	id string,
	sort string,
) ([]entity.Payment, error) {

	query := `
		SELECT id, merchant, amount, status, created_at
		FROM payments
		WHERE 1=1
	`

	args := []interface{}{}

	if status != "" {
		query += " AND status = ?"
		args = append(args, status)
	}

	if id != "" {
		query += " AND id = ?"
		args = append(args, id)
	}

	if sort != "" {
		query += " ORDER BY " + sort
	} else {
		query += " ORDER BY created_at DESC"
	}

	query += " LIMIT 10"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var payments []entity.Payment

	for rows.Next() {
		var p entity.Payment
		err := rows.Scan(
			&p.ID,
			&p.Merchant,
			&p.Amount,
			&p.Status,
			&p.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		payments = append(payments, p)
	}

	return payments, nil
}
