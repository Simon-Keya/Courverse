package outbox

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestClaimRetryAndDeliveredPayloadCleanup(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not configured")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err = pool.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	var id string
	err = pool.QueryRow(ctx, `INSERT INTO outbox_events(event_type,aggregate_type,aggregate_id,payload,available_at) VALUES('test.outbox','test',gen_random_uuid(),'{}'::jsonb,now()-interval '1 day') RETURNING id`).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Exec(context.Background(), `DELETE FROM outbox_events WHERE id=$1`, id)
	repo := &Repository{DB: pool}
	event, err := repo.Claim(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if event == nil || event.ID != id {
		t.Fatalf("expected to claim %s, got %#v", id, event)
	}
	if err = repo.Failed(ctx, *event, context.DeadlineExceeded); err != nil {
		t.Fatal(err)
	}
	if _, err = pool.Exec(ctx, `UPDATE outbox_events SET available_at=now() WHERE id=$1`, id); err != nil {
		t.Fatal(err)
	}
	retry, err := repo.Claim(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if retry == nil || retry.ID != id || retry.Attempts != 2 {
		t.Fatalf("expected second attempt for %s, got %#v", id, retry)
	}
	if err = repo.Delivered(ctx, id); err != nil {
		t.Fatal(err)
	}
	var status string
	var payload string
	err = pool.QueryRow(ctx, `SELECT status::text,payload::text FROM outbox_events WHERE id=$1`, id).Scan(&status, &payload)
	if err != nil {
		t.Fatal(err)
	}
	if status != "DELIVERED" || payload != "{}" {
		t.Fatalf("delivered event not cleaned: status=%s payload=%s", status, payload)
	}
}

func TestConcurrentWorkersDoNotClaimSameOutboxEvent(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not configured")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err = pool.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	var id string
	if err = pool.QueryRow(ctx, `INSERT INTO outbox_events(event_type,aggregate_type,aggregate_id,payload,available_at) VALUES('test.outbox.concurrent','test',gen_random_uuid(),'{}'::jsonb,now()-interval '1 day') RETURNING id`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = pool.Exec(context.Background(), `DELETE FROM outbox_events WHERE id=$1`, id) }()

	repo := NewRepository(pool)
	start := make(chan struct{})
	type claimResult struct {
		event *Event
		err   error
	}
	results := make(chan claimResult, 2)
	for i := 0; i < 2; i++ {
		go func() {
			<-start
			event, claimErr := repo.Claim(ctx)
			results <- claimResult{event: event, err: claimErr}
		}()
	}
	close(start)

	claimed := 0
	for i := 0; i < 2; i++ {
		result := <-results
		if result.err != nil {
			t.Fatalf("claim failed: %v", result.err)
		}
		if result.event != nil {
			if result.event.ID != id {
				t.Fatalf("claimed unexpected event %s", result.event.ID)
			}
			claimed++
		}
	}
	if claimed != 1 {
		t.Fatalf("expected exactly one worker to claim the event, got %d", claimed)
	}
}
