package certificates

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type certificatePaymentFixture struct {
	userID       string
	courseID     string
	versionID    string
	enrollmentID string
	completionID string
	orderID      string
	orderRef     string
	sessionID    string
}

func newCertificatePaymentFixture(t *testing.T, pool *pgxpool.Pool) certificatePaymentFixture {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	f := certificatePaymentFixture{orderRef: "cv-it-" + suffix, sessionID: "cs_it_" + suffix}
	if err = tx.QueryRow(ctx, `INSERT INTO users(email,username,password_hash,first_name,last_name,email_verified_at)
		VALUES($1,$2,'integration-test-hash','Test','Learner',now()) RETURNING id`, "certificate-payment-"+suffix+"@example.test", "cert-payment-"+suffix).Scan(&f.userID); err != nil {
		t.Fatal(err)
	}
	if err = tx.QueryRow(ctx, `INSERT INTO courses(slug,created_by,certificate_mode,certificate_price_minor,certificate_currency)
		VALUES($1,$2,'PAID',150000,'KES') RETURNING id`, "certificate-payment-"+suffix, f.userID).Scan(&f.courseID); err != nil {
		t.Fatal(err)
	}
	if err = tx.QueryRow(ctx, `INSERT INTO course_versions(course_id,version_number,title,description,certificate_mode,certificate_price_minor,certificate_currency,created_by)
		VALUES($1,1,'Integration Course','A course used only by payment repository integration tests.','PAID',150000,'KES',$2) RETURNING id`, f.courseID, f.userID).Scan(&f.versionID); err != nil {
		t.Fatal(err)
	}
	if err = tx.QueryRow(ctx, `INSERT INTO enrollments(user_id,course_id,course_version_id,status)
		VALUES($1,$2,$3,'COMPLETED') RETURNING id`, f.userID, f.courseID, f.versionID).Scan(&f.enrollmentID); err != nil {
		t.Fatal(err)
	}
	if err = tx.QueryRow(ctx, `INSERT INTO course_completions(user_id,course_id,enrollment_id,course_version_id,completion_snapshot)
		VALUES($1,$2,$3,$4,'{}'::jsonb) RETURNING id`, f.userID, f.courseID, f.enrollmentID, f.versionID).Scan(&f.completionID); err != nil {
		t.Fatal(err)
	}
	if err = tx.QueryRow(ctx, `INSERT INTO certificate_orders(order_reference,user_id,completion_id,amount_minor,currency,status)
		VALUES($1,$2,$3,150000,'KES','PENDING') RETURNING id`, f.orderRef, f.userID, f.completionID).Scan(&f.orderID); err != nil {
		t.Fatal(err)
	}
	if _, err = tx.Exec(ctx, `INSERT INTO payments(certificate_order_id,provider,provider_checkout_request_id,amount_minor,currency,status,idempotency_key)
		VALUES($1,'stripe',$2,150000,'KES','PENDING',$3)`, f.orderID, f.sessionID, "stripe-"+f.orderRef); err != nil {
		t.Fatal(err)
	}
	if err = tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cleanupCancel()
		_, _ = pool.Exec(cleanupCtx, `DELETE FROM payment_events WHERE provider IN ('stripe','paystack') AND provider_event_id LIKE $1`, f.orderRef+"-%")
		_, _ = pool.Exec(cleanupCtx, `DELETE FROM certificates WHERE completion_id=$1`, f.completionID)
		_, _ = pool.Exec(cleanupCtx, `DELETE FROM payments WHERE certificate_order_id=$1`, f.orderID)
		_, _ = pool.Exec(cleanupCtx, `DELETE FROM certificate_orders WHERE id=$1`, f.orderID)
		_, _ = pool.Exec(cleanupCtx, `DELETE FROM course_completions WHERE id=$1`, f.completionID)
		_, _ = pool.Exec(cleanupCtx, `DELETE FROM enrollments WHERE id=$1`, f.enrollmentID)
		_, _ = pool.Exec(cleanupCtx, `DELETE FROM course_versions WHERE id=$1`, f.versionID)
		_, _ = pool.Exec(cleanupCtx, `DELETE FROM courses WHERE id=$1`, f.courseID)
		_, _ = pool.Exec(cleanupCtx, `DELETE FROM users WHERE id=$1`, f.userID)
	})
	return f
}

func openCertificateIntegrationDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not configured")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	if err = pool.Ping(ctx); err != nil {
		pool.Close()
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func processFixtureStripeSuccess(ctx context.Context, repo *Repository, f certificatePaymentFixture, eventID string, amount int64, currency, orderReference string) error {
	return repo.ProcessStripeWebhookEvent(ctx, eventID, "checkout.session.completed", []byte(`{"id":"`+eventID+`"}`), f.sessionID, "pi_"+eventID, "paid", amount, currency, orderReference)
}

func TestStripePaymentWebhookRejectsAmountCurrencyAndReferenceMismatch(t *testing.T) {
	pool := openCertificateIntegrationDB(t)
	f := newCertificatePaymentFixture(t, pool)
	repo := &Repository{DB: pool}
	ctx := context.Background()

	cases := []struct {
		name     string
		amount   int64
		currency string
		orderRef string
	}{
		{name: "wrong amount", amount: 149999, currency: "KES", orderRef: f.orderRef},
		{name: "wrong currency", amount: 150000, currency: "USD", orderRef: f.orderRef},
		{name: "wrong order reference", amount: 150000, currency: "KES", orderRef: "another-order"},
	}
	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := processFixtureStripeSuccess(ctx, repo, f, fmt.Sprintf("%s-mismatch-%d", f.orderRef, i), tc.amount, tc.currency, tc.orderRef)
			if !errors.Is(err, ErrPaymentMismatch) {
				t.Fatalf("expected ErrPaymentMismatch, got %v", err)
			}
		})
	}

	var paymentStatus, orderStatus string
	if err := pool.QueryRow(ctx, `SELECT p.status::text,o.status::text FROM payments p JOIN certificate_orders o ON o.id=p.certificate_order_id WHERE o.id=$1`, f.orderID).Scan(&paymentStatus, &orderStatus); err != nil {
		t.Fatal(err)
	}
	if paymentStatus != "PENDING" || orderStatus != "PENDING" {
		t.Fatalf("mismatched provider events changed order state: payment=%s order=%s", paymentStatus, orderStatus)
	}
}

func TestStripePaymentWebhookDuplicateDeliveryIsIdempotent(t *testing.T) {
	pool := openCertificateIntegrationDB(t)
	f := newCertificatePaymentFixture(t, pool)
	repo := &Repository{DB: pool}
	ctx := context.Background()
	eventID := f.orderRef + "-duplicate"
	for i := 0; i < 2; i++ {
		if err := processFixtureStripeSuccess(ctx, repo, f, eventID, 150000, "KES", f.orderRef); err != nil {
			t.Fatalf("delivery %d failed: %v", i+1, err)
		}
	}
	var certificates, events, processed int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM certificates WHERE completion_id=$1 AND status='VALID'`, f.completionID).Scan(&certificates); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*),count(*) FILTER (WHERE processed_at IS NOT NULL) FROM payment_events WHERE provider='stripe' AND provider_event_id=$1`, eventID).Scan(&events, &processed); err != nil {
		t.Fatal(err)
	}
	if certificates != 1 || events != 1 || processed != 1 {
		t.Fatalf("duplicate delivery should produce one certificate and one processed event: certs=%d events=%d processed=%d", certificates, events, processed)
	}
}

func TestConcurrentStripeSuccessEventsIssueAtMostOneCertificate(t *testing.T) {
	pool := openCertificateIntegrationDB(t)
	f := newCertificatePaymentFixture(t, pool)
	repo := &Repository{DB: pool}
	ctx := context.Background()
	start := make(chan struct{})
	results := make(chan error, 2)
	for i := 0; i < 2; i++ {
		eventID := fmt.Sprintf("%s-concurrent-%d", f.orderRef, i)
		go func(id string) {
			<-start
			results <- processFixtureStripeSuccess(ctx, repo, f, id, 150000, "KES", f.orderRef)
		}(eventID)
	}
	close(start)
	for i := 0; i < 2; i++ {
		if err := <-results; err != nil {
			t.Fatalf("concurrent success event failed: %v", err)
		}
	}
	var certificates, processedEvents int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM certificates WHERE completion_id=$1 AND status='VALID'`, f.completionID).Scan(&certificates); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM payment_events WHERE provider='stripe' AND provider_event_id LIKE $1 AND processed_at IS NOT NULL`, f.orderRef+"-concurrent-%").Scan(&processedEvents); err != nil {
		t.Fatal(err)
	}
	if certificates != 1 || processedEvents != 2 {
		t.Fatalf("concurrent success events should be idempotent: certificates=%d processed_events=%d", certificates, processedEvents)
	}
}

func TestLateStripeSuccessCannotReviveFailedOrder(t *testing.T) {
	pool := openCertificateIntegrationDB(t)
	f := newCertificatePaymentFixture(t, pool)
	repo := &Repository{DB: pool}
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `UPDATE payments SET status='FAILED' WHERE certificate_order_id=$1`, f.orderID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE certificate_orders SET status='FAILED' WHERE id=$1`, f.orderID); err != nil {
		t.Fatal(err)
	}
	if err := processFixtureStripeSuccess(ctx, repo, f, f.orderRef+"-late-success", 150000, "KES", f.orderRef); !errors.Is(err, ErrConflict) {
		t.Fatalf("expected ErrConflict for late success on failed order, got %v", err)
	}
	var certificates int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM certificates WHERE completion_id=$1 AND status='VALID'`, f.completionID).Scan(&certificates); err != nil {
		t.Fatal(err)
	}
	if certificates != 0 {
		t.Fatalf("late success issued %d certificates for a failed order", certificates)
	}
}

func TestPaystackVerifiedSuccessEventIsIdempotent(t *testing.T) {
	pool := openCertificateIntegrationDB(t)
	f := newCertificatePaymentFixture(t, pool)
	repo := &Repository{DB: pool}
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `UPDATE payments SET provider='paystack' WHERE certificate_order_id=$1`, f.orderID); err != nil {
		t.Fatal(err)
	}
	eventID := f.orderRef + "-paystack-success"
	for i := 0; i < 2; i++ {
		err := repo.ProcessPaystackWebhookEvent(ctx, eventID, "charge.success", []byte(`{"event":"charge.success"}`), f.sessionID, "paystack-txn-"+f.orderRef, "success", 150000, "KES", f.orderRef)
		if err != nil {
			t.Fatalf("Paystack delivery %d failed: %v", i+1, err)
		}
	}
	var certificates, events, processed int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM certificates WHERE completion_id=$1 AND status='VALID'`, f.completionID).Scan(&certificates); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*),count(*) FILTER (WHERE processed_at IS NOT NULL) FROM payment_events WHERE provider='paystack' AND provider_event_id=$1`, eventID).Scan(&events, &processed); err != nil {
		t.Fatal(err)
	}
	if certificates != 1 || events != 1 || processed != 1 {
		t.Fatalf("Paystack duplicate delivery should produce one certificate and one processed event: certs=%d events=%d processed=%d", certificates, events, processed)
	}
}

func TestPaystackVerifiedSuccessRejectsMismatchedAmount(t *testing.T) {
	pool := openCertificateIntegrationDB(t)
	f := newCertificatePaymentFixture(t, pool)
	repo := &Repository{DB: pool}
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `UPDATE payments SET provider='paystack' WHERE certificate_order_id=$1`, f.orderID); err != nil {
		t.Fatal(err)
	}
	err := repo.ProcessPaystackWebhookEvent(ctx, f.orderRef+"-paystack-mismatch", "charge.success", []byte(`{"event":"charge.success"}`), f.sessionID, "paystack-txn-"+f.orderRef, "success", 149999, "KES", f.orderRef)
	if !errors.Is(err, ErrPaymentMismatch) {
		t.Fatalf("expected ErrPaymentMismatch, got %v", err)
	}
	var paymentStatus, orderStatus string
	if err = pool.QueryRow(ctx, `SELECT p.status::text,o.status::text FROM payments p JOIN certificate_orders o ON o.id=p.certificate_order_id WHERE o.id=$1`, f.orderID).Scan(&paymentStatus, &orderStatus); err != nil {
		t.Fatal(err)
	}
	if paymentStatus != "PENDING" || orderStatus != "PENDING" {
		t.Fatalf("mismatched Paystack event changed order state: payment=%s order=%s", paymentStatus, orderStatus)
	}
}
