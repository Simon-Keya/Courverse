package outbox

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/courverse/courverse-api/internal/database/dbq"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Event struct {
	ID, Type string
	Payload  json.RawMessage
	Attempts int
}

type Repository struct {
	DB *pgxpool.Pool
	Q  *dbq.Queries
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{DB: db, Q: dbq.New(db)}
}

func (r *Repository) queries() *dbq.Queries {
	if r.Q != nil {
		return r.Q
	}
	// Avoid mutating shared repository state on first concurrent worker use.
	return dbq.New(r.DB)
}

// Claim recovers expired leases then claims the next available event under
// FOR UPDATE SKIP LOCKED. Transaction boundaries and concurrency semantics
// are preserved.
func (r *Repository) Claim(ctx context.Context) (*Event, error) {
	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	q := r.queries().WithTx(tx)

	if err = q.ExpireStaleOutboxLeases(ctx); err != nil {
		return nil, err
	}
	claimed, err := q.ClaimOutboxEvent(ctx)
	if err == pgx.ErrNoRows {
		if e := tx.Commit(ctx); e != nil {
			return nil, e
		}
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &Event{
		ID: claimed.ID, Type: claimed.Type,
		Payload: json.RawMessage(claimed.Payload), Attempts: claimed.Attempts,
	}, nil
}

func (r *Repository) Delivered(ctx context.Context, id string) error {
	n, err := r.queries().MarkOutboxDelivered(ctx, id)
	if err != nil {
		return err
	}
	if n != 1 {
		return errors.New("outbox event lease lost before acknowledgement")
	}
	return nil
}

func (r *Repository) Failed(ctx context.Context, event Event, cause error) error {
	delay := time.Duration(5*(1<<min(event.Attempts, 9))) * time.Second
	if delay > time.Hour {
		delay = time.Hour
	}
	dead := event.Attempts >= 8
	message := cause.Error()
	if len(message) > 1000 {
		message = message[:1000]
	}
	n, err := r.queries().MarkOutboxFailed(ctx, event.ID, dead, time.Now().Add(delay), message)
	if err != nil {
		return err
	}
	if n != 1 {
		return errors.New("outbox event lease lost before failure update")
	}
	return nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
