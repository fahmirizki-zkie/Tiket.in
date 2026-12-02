package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"tiket-in-backend/app/model"
)

const maxOutboxRetries = 10

type OutboxRepository struct {
	pool *pgxpool.Pool
}

func NewOutboxRepository(pool *pgxpool.Pool) *OutboxRepository {
	return &OutboxRepository{pool: pool}
}

// CreateWithTx menyimpan event outbox dalam transaksi yang sama
func (r *OutboxRepository) CreateWithTx(ctx context.Context, tx pgx.Tx, eventType string, payload any) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal outbox payload: %w", err)
	}

	query := `
		INSERT INTO outboxes (event_type, payload, status, retry_count, created_at, updated_at)
		VALUES ($1, $2, 'pending', 0, now(), now())`

	_, err = tx.Exec(ctx, query, eventType, raw)
	if err != nil {
		return fmt.Errorf("insert outbox: %w", err)
	}
	return nil
}

// FetchPending mengklaim daftar outbox secara atomik (SKIP LOCKED) dengan jeda retry 15 detik
func (r *OutboxRepository) FetchPending(ctx context.Context, limit int) ([]model.Outbox, error) {
	if r.pool == nil {
		return nil, nil
	}
	if limit <= 0 {
		limit = 10
	}

	query := `
		WITH next_items AS (
			SELECT id
			FROM outboxes
			WHERE retry_count < $1
			  AND (
				(status = 'pending' AND (retry_count = 0 OR updated_at <= now() - interval '15 seconds'))
				OR (status = 'processing' AND updated_at <= now() - interval '1 minute')
			  )
			ORDER BY created_at ASC
			LIMIT $2
			FOR UPDATE SKIP LOCKED
		)
		UPDATE outboxes o
		SET status = 'processing',
		    updated_at = now()
		FROM next_items
		WHERE o.id = next_items.id
		RETURNING o.id, o.event_type, o.payload, o.status, o.retry_count, o.created_at, o.updated_at`

	rows, err := r.pool.Query(ctx, query, maxOutboxRetries, limit)
	if err != nil {
		return nil, fmt.Errorf("fetch pending outbox: %w", err)
	}
	defer rows.Close()

	var list []model.Outbox
	for rows.Next() {
		var o model.Outbox
		if err := rows.Scan(&o.ID, &o.EventType, &o.Payload, &o.Status, &o.RetryCount, &o.CreatedAt, &o.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan outbox: %w", err)
		}
		list = append(list, o)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate outbox: %w", err)
	}
	return list, nil
}

// MarkCompleted mengubah status outbox menjadi completed
func (r *OutboxRepository) MarkCompleted(ctx context.Context, id int64) error {
	if r.pool == nil {
		return nil
	}
	query := `
		UPDATE outboxes
		SET status = 'completed', updated_at = now()
		WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, id)
	return err
}

// IncrementRetry menambah jumlah percobaan gagal hingga batas maxOutboxRetries
func (r *OutboxRepository) IncrementRetry(ctx context.Context, id int64) error {
	if r.pool == nil {
		return nil
	}
	query := `
		UPDATE outboxes
		SET retry_count = retry_count + 1,
		    status = CASE WHEN retry_count + 1 >= $1 THEN 'failed' ELSE 'pending' END,
		    updated_at = now()
		WHERE id = $2`
	_, err := r.pool.Exec(ctx, query, maxOutboxRetries, id)
	return err
}
