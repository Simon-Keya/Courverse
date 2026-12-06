package certificates

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound        = errors.New("not found")
	ErrForbidden       = errors.New("forbidden")
	ErrNotEligible     = errors.New("not eligible")
	ErrConflict        = errors.New("conflict")
	ErrDisabled        = errors.New("certificates disabled")
	ErrPaymentReq      = errors.New("payment required")
	ErrPaymentMismatch = errors.New("payment details do not match the certificate order")
)

type Eligibility struct {
	Eligible        bool
	CertificateMode string
	PriceMinor      int64
	Currency        string
	CompletionID    string
	CourseID        string
	CourseTitle     string
	HasValidCert    bool
	CredentialID    string
	PendingOrderID  string
	PendingOrderRef string
}

type Certificate struct {
	ID, CredentialID, UserID, CourseID, CompletionID string
	CourseTitle                                      string
	Status                                           string
	IssuedAt                                         time.Time
	LearnerName                                      string
}

type Repository struct{ DB *pgxpool.Pool }

func (r *Repository) GetEligibility(ctx context.Context, userID, courseID string) (Eligibility, error) {
	var e Eligibility
	err := r.DB.QueryRow(ctx, `
		SELECT cc.id, cc.course_id, cv.title, cv.certificate_mode,
		       cv.certificate_price_minor, cv.certificate_currency
		FROM course_completions cc
		JOIN course_versions cv ON cv.id = cc.course_version_id
		WHERE cc.user_id = $1 AND cc.course_id = $2
		ORDER BY cc.completed_at DESC LIMIT 1`, userID, courseID).
		Scan(&e.CompletionID, &e.CourseID, &e.CourseTitle, &e.CertificateMode, &e.PriceMinor, &e.Currency)
	if err == pgx.ErrNoRows {
		return e, ErrNotEligible
	}
	if err != nil {
		return e, err
	}
	if e.CertificateMode == "DISABLED" {
		return e, ErrDisabled
	}
	e.Eligible = true

	var cred string
	err = r.DB.QueryRow(ctx, `
		SELECT credential_id FROM certificates
		WHERE user_id=$1 AND course_id=$2 AND status='VALID' LIMIT 1`, userID, courseID).Scan(&cred)
	if err == nil {
		e.HasValidCert = true
		e.CredentialID = cred
	}

	var oid, oref string
	err = r.DB.QueryRow(ctx, `
		SELECT id, order_reference FROM certificate_orders
		WHERE user_id=$1 AND completion_id=$2 AND status='PENDING' LIMIT 1`, userID, e.CompletionID).
		Scan(&oid, &oref)
	if err == nil {
		e.PendingOrderID = oid
		e.PendingOrderRef = oref
	}
	return e, nil
}

func newCredentialID() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "CV-" + hex.EncodeToString(b), nil
}

func newOrderRef() (string, error) {
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "ORD-" + hex.EncodeToString(b), nil
}

// IssueFree creates a VALID certificate when certificate_mode is FREE.
func (r *Repository) IssueFree(ctx context.Context, userID, courseID string) (Certificate, error) {
	el, err := r.GetEligibility(ctx, userID, courseID)
	if err != nil {
		return Certificate{}, err
	}
	if el.HasValidCert {
		return r.GetByCredential(ctx, el.CredentialID)
	}
	if el.CertificateMode != "FREE" {
		return Certificate{}, ErrPaymentReq
	}

	cred, err := newCredentialID()
	if err != nil {
		return Certificate{}, err
	}
	var cert Certificate
	err = r.DB.QueryRow(ctx, `
		INSERT INTO certificates(
			credential_id, user_id, course_id, completion_id,
			recipient_name_snapshot, course_title_snapshot, status, issued_at
		)
		SELECT $1, $2, $3, cc.id,
		       trim(both FROM COALESCE(u.first_name,'') || ' ' || COALESCE(u.last_name,'')),
		       cv.title, 'VALID', now()
		FROM course_completions cc
		JOIN course_versions cv ON cv.id = cc.course_version_id
		JOIN users u ON u.id = cc.user_id
		WHERE cc.id = $4 AND cc.user_id = $2 AND cc.course_id = $3
		ON CONFLICT DO NOTHING
		RETURNING id, credential_id, user_id, course_id, completion_id, status, issued_at`,
		cred, userID, courseID, el.CompletionID).
		Scan(&cert.ID, &cert.CredentialID, &cert.UserID, &cert.CourseID, &cert.CompletionID, &cert.Status, &cert.IssuedAt)
	if err == pgx.ErrNoRows {
		// Another concurrent request may have issued the certificate after our
		// eligibility read. Return that immutable record instead of failing.
		err = r.DB.QueryRow(ctx, `
			SELECT id, credential_id, user_id, course_id, completion_id, status, issued_at,
			       course_title_snapshot, recipient_name_snapshot
			FROM certificates WHERE completion_id=$1 AND status='VALID'`, el.CompletionID).
			Scan(&cert.ID, &cert.CredentialID, &cert.UserID, &cert.CourseID, &cert.CompletionID,
				&cert.Status, &cert.IssuedAt, &cert.CourseTitle, &cert.LearnerName)
		return cert, err
	}
	if err != nil {
		return Certificate{}, err
	}
	cert.CourseTitle = el.CourseTitle
	return cert, nil
}

// GetByCredential retrieves a certificate by its public credential identifier.
// It intentionally returns every status so verification can distinguish valid,
// revoked and replaced certificates.
func (r *Repository) GetByCredential(ctx context.Context, credentialID string) (Certificate, error) {
	var cert Certificate

	err := r.DB.QueryRow(ctx, `
        SELECT id, credential_id, user_id, course_id, completion_id,
               status, issued_at, course_title_snapshot, recipient_name_snapshot
        FROM certificates
        WHERE credential_id = $1`,
		credentialID,
	).Scan(
		&cert.ID,
		&cert.CredentialID,
		&cert.UserID,
		&cert.CourseID,
		&cert.CompletionID,
		&cert.Status,
		&cert.IssuedAt,
		&cert.CourseTitle,
		&cert.LearnerName,
	)

	if err == pgx.ErrNoRows {
		return Certificate{}, ErrNotFound
	}
	if err != nil {
		return Certificate{}, err
	}

	return cert, nil
}

// ListMine returns every certificate belonging to a learner, newest first.
// All statuses are included so learners can see revoked and replaced certificates.
func (r *Repository) ListMine(ctx context.Context, userID string) ([]Certificate, error) {
	rows, err := r.DB.Query(ctx, `
        SELECT id, credential_id, user_id, course_id, completion_id,
               status, issued_at, course_title_snapshot, recipient_name_snapshot
        FROM certificates
        WHERE user_id = $1
        ORDER BY issued_at DESC, id DESC
    `, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	certificates := make([]Certificate, 0)

	for rows.Next() {
		var cert Certificate
		if err := rows.Scan(
			&cert.ID,
			&cert.CredentialID,
			&cert.UserID,
			&cert.CourseID,
			&cert.CompletionID,
			&cert.Status,
			&cert.IssuedAt,
			&cert.CourseTitle,
			&cert.LearnerName,
		); err != nil {
			return nil, err
		}

		certificates = append(certificates, cert)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return certificates, nil
}

// CreatePaidOrder preserves the Stripe-compatible entry point for existing callers.
func (r *Repository) CreatePaidOrder(ctx context.Context, userID, courseID string) (orderID, orderRef string, amountMinor int64, currency string, err error) {
	return r.CreatePaidOrderForProvider(ctx, userID, courseID, "stripe")
}

func (r *Repository) CreatePaidOrderForProvider(ctx context.Context, userID, courseID, provider string) (orderID, orderRef string, amountMinor int64, currency string, err error) {
	provider = strings.ToLower(strings.TrimSpace(provider))
	if provider != "stripe" && provider != "paystack" {
		return "", "", 0, "", fmt.Errorf("unsupported payment provider")
	}
	el, err := r.GetEligibility(ctx, userID, courseID)
	if err != nil {
		return "", "", 0, "", err
	}
	if el.HasValidCert {
		return "", "", 0, "", ErrConflict
	}
	if el.CertificateMode != "PAID" {
		return "", "", 0, "", ErrNotEligible
	}
	ref, err := newOrderRef()
	if err != nil {
		return "", "", 0, "", err
	}
	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return "", "", 0, "", err
	}
	defer tx.Rollback(ctx)

	// Serialize order creation for this learner/completion pair. The partial
	// unique index remains the final database guard if callers bypass this path.
	lockKey := userID + ":" + el.CompletionID
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, lockKey); err != nil {
		return "", "", 0, "", err
	}
	var validCertificateID string
	checkErr := tx.QueryRow(ctx, `SELECT id FROM certificates WHERE completion_id=$1 AND status='VALID' LIMIT 1`, el.CompletionID).Scan(&validCertificateID)
	if checkErr == nil {
		return "", "", 0, "", ErrConflict
	}
	if checkErr != pgx.ErrNoRows {
		return "", "", 0, "", checkErr
	}
	var existingOrderID, existingOrderRef string
	err = tx.QueryRow(ctx, `
		SELECT id, order_reference FROM certificate_orders
		WHERE user_id=$1 AND completion_id=$2 AND status='PENDING'
		LIMIT 1`, userID, el.CompletionID).Scan(&existingOrderID, &existingOrderRef)
	if err == nil {
		orderID, orderRef = existingOrderID, existingOrderRef
	} else if err != pgx.ErrNoRows {
		return "", "", 0, "", err
	} else {
		err = tx.QueryRow(ctx, `
			INSERT INTO certificate_orders(order_reference, user_id, completion_id, amount_minor, currency, status)
			VALUES($1,$2,$3,$4,$5,'PENDING') RETURNING id`,
			ref, userID, el.CompletionID, el.PriceMinor, el.Currency).Scan(&orderID)
		if err != nil {
			return "", "", 0, "", err
		}
		orderRef = ref
	}
	idem := fmt.Sprintf("%s-%s", provider, orderID)
	_, err = tx.Exec(ctx, `
		INSERT INTO payments(certificate_order_id, provider, amount_minor, currency, status, idempotency_key)
		VALUES($1,$5,$2,$3,'CREATED',$4) ON CONFLICT (certificate_order_id, provider) DO NOTHING`, orderID, el.PriceMinor, el.Currency, idem, provider)
	if err != nil {
		return "", "", 0, "", err
	}
	if err = tx.Commit(ctx); err != nil {
		return "", "", 0, "", err
	}
	return orderID, orderRef, el.PriceMinor, el.Currency, nil
}

func (r *Repository) AttachStripeSession(ctx context.Context, orderID, sessionID string) error {
	tag, err := r.DB.Exec(ctx, `
		UPDATE payments SET provider_checkout_request_id=$2, status='PENDING', updated_at=now()
		WHERE certificate_order_id=$1 AND provider='stripe' AND status IN ('CREATED','PENDING')`,
		orderID, sessionID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// canFulfillPaidOrder prevents a late or out-of-order success event from reviving a failed,
// cancelled or expired order. Reprocessing an already-paid order remains idempotent.
func canFulfillPaidOrder(paymentStatus, orderStatus string) bool {
	if orderStatus == "PENDING" && (paymentStatus == "CREATED" || paymentStatus == "PENDING") {
		return true
	}
	return paymentStatus == "SUCCEEDED" && orderStatus == "PAID"
}

// ProcessStripeWebhookEvent handles signed Stripe events transactionally.
// Never trust browser redirects alone.
// ProcessStripeWebhookEvent stores, serializes and processes one Stripe event in a
// single transaction. The event is marked processed only after its business effects
// have committed, so Stripe retries can recover from transient database failures.
func (r *Repository) ProcessStripeWebhookEvent(
	ctx context.Context,
	eventID, eventType string,
	payload []byte,
	sessionID, paymentIntentID, paymentStatus string,
	amountTotal int64, currency, clientReferenceID string,
) error {
	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `
		INSERT INTO payment_events(provider, provider_event_id, event_type, payload)
		VALUES('stripe',$1,$2,$3)
		ON CONFLICT (provider, provider_event_id) DO NOTHING`, eventID, eventType, payload)
	if err != nil {
		return err
	}

	var processedAt *time.Time
	err = tx.QueryRow(ctx, `
		SELECT processed_at FROM payment_events
		WHERE provider='stripe' AND provider_event_id=$1
		FOR UPDATE`, eventID).Scan(&processedAt)
	if err != nil {
		return err
	}
	if processedAt != nil {
		return tx.Commit(ctx)
	}

	isPaidCheckout := (eventType == "checkout.session.completed" || eventType == "checkout.session.async_payment_succeeded") && paymentStatus == "paid"
	if eventType == "checkout.session.async_payment_failed" || eventType == "checkout.session.expired" {
		if sessionID == "" {
			return fmt.Errorf("stripe checkout event is missing session id")
		}
		var paymentID, orderID, orderRef string
		err = tx.QueryRow(ctx, `
			SELECT p.id, o.id, o.order_reference
			FROM payments p
			JOIN certificate_orders o ON o.id=p.certificate_order_id
			WHERE p.provider='stripe' AND p.provider_checkout_request_id=$1
			FOR UPDATE OF p, o`, sessionID).Scan(&paymentID, &orderID, &orderRef)
		if err == pgx.ErrNoRows {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if clientReferenceID != "" && clientReferenceID != orderRef {
			return ErrPaymentMismatch
		}
		paymentState, orderState := "FAILED", "FAILED"
		if eventType == "checkout.session.expired" {
			paymentState, orderState = "EXPIRED", "EXPIRED"
		}
		if _, err = tx.Exec(ctx, `
			UPDATE payments SET status=$2, updated_at=now()
			WHERE id=$1 AND status IN ('CREATED','PENDING')`, paymentID, paymentState); err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, `
			UPDATE certificate_orders SET status=$2, updated_at=now()
			WHERE id=$1 AND status='PENDING'`, orderID, orderState); err != nil {
			return err
		}
	}
	if isPaidCheckout {
		if sessionID == "" || amountTotal <= 0 || currency == "" || clientReferenceID == "" {
			return fmt.Errorf("stripe checkout event is missing required payment fields")
		}
		var paymentID, orderID, userID, completionID, courseID, expectedRef string
		var paymentStatus, orderStatus string
		var expectedAmount int64
		var expectedCurrency string
		err = tx.QueryRow(ctx, `
			SELECT p.id, o.id, o.user_id, o.completion_id, cc.course_id,
			       p.amount_minor, p.currency, o.order_reference, p.status::text, o.status::text
			FROM payments p
			JOIN certificate_orders o ON o.id = p.certificate_order_id
			JOIN course_completions cc ON cc.id = o.completion_id
			WHERE p.provider='stripe' AND p.provider_checkout_request_id=$1
			FOR UPDATE OF p, o`, sessionID).
			Scan(&paymentID, &orderID, &userID, &completionID, &courseID, &expectedAmount, &expectedCurrency, &expectedRef, &paymentStatus, &orderStatus)
		if err == pgx.ErrNoRows {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if amountTotal != expectedAmount || !strings.EqualFold(currency, strings.TrimSpace(expectedCurrency)) || clientReferenceID != expectedRef {
			return ErrPaymentMismatch
		}
		if !canFulfillPaidOrder(paymentStatus, orderStatus) {
			return ErrConflict
		}

		// A previously paid order is safe to process again; the unique certificate
		// constraints and event lock guarantee at-most-one valid certificate.
		_, err = tx.Exec(ctx, `
			UPDATE payments SET status='SUCCEEDED',
			       provider_transaction_id=COALESCE(NULLIF($2,''), provider_transaction_id), updated_at=now()
			WHERE id=$1`, paymentID, paymentIntentID)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			UPDATE certificate_orders SET status='PAID', updated_at=now()
			WHERE id=$1 AND status IN ('PENDING','PAID')`, orderID)
		if err != nil {
			return err
		}

		var existingID string
		err = tx.QueryRow(ctx, `
			SELECT id FROM certificates WHERE completion_id=$1 AND status='VALID' LIMIT 1`, completionID).Scan(&existingID)
		if err != nil && err != pgx.ErrNoRows {
			return err
		}
		if err == pgx.ErrNoRows {
			cred, genErr := newCredentialID()
			if genErr != nil {
				return genErr
			}
			_, err = tx.Exec(ctx, `
				INSERT INTO certificates(
					credential_id, user_id, course_id, completion_id, certificate_order_id,
					recipient_name_snapshot, course_title_snapshot, status, issued_at
				)
				SELECT $1, $2, $3, cc.id, $4,
				       trim(both FROM COALESCE(u.first_name,'') || ' ' || COALESCE(u.last_name,'')),
				       cv.title, 'VALID', now()
				FROM course_completions cc
				JOIN course_versions cv ON cv.id=cc.course_version_id
				JOIN users u ON u.id=cc.user_id
				WHERE cc.id=$5 AND cc.user_id=$2 AND cc.course_id=$3`,
				cred, userID, courseID, orderID, completionID)
			if err != nil {
				return err
			}
		}
	}

	_, err = tx.Exec(ctx, `
		UPDATE payment_events SET processed_at=now(), processing_error=NULL
		WHERE provider='stripe' AND provider_event_id=$1`, eventID)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// ProcessPaystackWebhookEvent records a signed Paystack event and fulfills only after API verification.
func (r *Repository) ProcessPaystackWebhookEvent(
	ctx context.Context,
	eventID, eventType string,
	payload []byte,
	reference, transactionID, paymentStatus string,
	amountMinor int64, currency, clientReferenceID string,
) error {
	if eventType != "charge.success" || paymentStatus != "success" || eventID == "" || reference == "" || amountMinor <= 0 || currency == "" {
		return fmt.Errorf("Paystack success event is missing required verified payment fields")
	}
	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `INSERT INTO payment_events(provider,provider_event_id,event_type,payload) VALUES('paystack',$1,$2,$3) ON CONFLICT(provider,provider_event_id) DO NOTHING`, eventID, eventType, payload)
	if err != nil {
		return err
	}
	var processedAt *time.Time
	err = tx.QueryRow(ctx, `SELECT processed_at FROM payment_events WHERE provider='paystack' AND provider_event_id=$1 FOR UPDATE`, eventID).Scan(&processedAt)
	if err != nil {
		return err
	}
	if processedAt != nil {
		return tx.Commit(ctx)
	}

	var paymentID, orderID, userID, completionID, courseID, expectedReference, expectedCurrency string
	var storedPaymentStatus, orderStatus string
	var expectedAmount int64
	err = tx.QueryRow(ctx, `
		SELECT p.id,o.id,o.user_id,o.completion_id,cc.course_id,p.amount_minor,p.currency,o.order_reference,p.status::text,o.status::text
		FROM payments p
		JOIN certificate_orders o ON o.id=p.certificate_order_id
		JOIN course_completions cc ON cc.id=o.completion_id
		WHERE p.provider='paystack' AND p.provider_checkout_request_id=$1
		FOR UPDATE OF p,o`, reference).Scan(&paymentID, &orderID, &userID, &completionID, &courseID, &expectedAmount, &expectedCurrency, &expectedReference, &storedPaymentStatus, &orderStatus)
	if err == pgx.ErrNoRows {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if clientReferenceID != expectedReference || amountMinor != expectedAmount || !strings.EqualFold(currency, strings.TrimSpace(expectedCurrency)) {
		return ErrPaymentMismatch
	}
	if !canFulfillPaidOrder(storedPaymentStatus, orderStatus) {
		return ErrConflict
	}

	_, err = tx.Exec(ctx, `UPDATE payments SET status='SUCCEEDED',provider_transaction_id=COALESCE(NULLIF($2,''),provider_transaction_id),updated_at=now() WHERE id=$1`, paymentID, transactionID)
	if err != nil {
		return err
	}
	orderTag, err := tx.Exec(ctx, `UPDATE certificate_orders SET status='PAID',updated_at=now() WHERE id=$1 AND status IN ('PENDING','PAID')`, orderID)
	if err != nil {
		return err
	}
	if orderTag.RowsAffected() == 0 {
		return ErrConflict
	}

	var existingID string
	err = tx.QueryRow(ctx, `SELECT id FROM certificates WHERE completion_id=$1 AND status='VALID' LIMIT 1`, completionID).Scan(&existingID)
	if err != nil && err != pgx.ErrNoRows {
		return err
	}
	if err == pgx.ErrNoRows {
		credential, genErr := newCredentialID()
		if genErr != nil {
			return genErr
		}
		_, err = tx.Exec(ctx, `INSERT INTO certificates(credential_id,user_id,course_id,completion_id,certificate_order_id,recipient_name_snapshot,course_title_snapshot,status,issued_at)
			SELECT $1,$2,$3,cc.id,$4,trim(both FROM COALESCE(u.first_name,'') || ' ' || COALESCE(u.last_name,'')),cv.title,'VALID',now()
			FROM course_completions cc JOIN course_versions cv ON cv.id=cc.course_version_id JOIN users u ON u.id=cc.user_id
			WHERE cc.id=$5 AND cc.user_id=$2 AND cc.course_id=$3`, credential, userID, courseID, orderID, completionID)
		if err != nil {
			return err
		}
	}
	_, err = tx.Exec(ctx, `UPDATE payment_events SET processed_at=now(),processing_error=NULL WHERE provider='paystack' AND provider_event_id=$1`, eventID)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// RevokeCertificate changes a valid certificate to REVOKED and records an immutable audit entry.
func (r *Repository) RevokeCertificate(ctx context.Context, actorID, credentialID, reason string) (Certificate, error) {
	if strings.TrimSpace(reason) == "" {
		return Certificate{}, fmt.Errorf("revocation reason is required")
	}
	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return Certificate{}, err
	}
	defer tx.Rollback(ctx)
	var cert Certificate
	err = tx.QueryRow(ctx, `SELECT id,credential_id,user_id,course_id,completion_id,status,issued_at,course_title_snapshot,recipient_name_snapshot FROM certificates WHERE credential_id=$1 FOR UPDATE`, credentialID).Scan(&cert.ID, &cert.CredentialID, &cert.UserID, &cert.CourseID, &cert.CompletionID, &cert.Status, &cert.IssuedAt, &cert.CourseTitle, &cert.LearnerName)
	if err == pgx.ErrNoRows {
		return Certificate{}, ErrNotFound
	}
	if err != nil {
		return Certificate{}, err
	}
	if cert.Status != "VALID" {
		return Certificate{}, ErrConflict
	}
	_, err = tx.Exec(ctx, `UPDATE certificates SET status='REVOKED',revoked_at=now(),revoked_by=$2,revocation_reason=$3 WHERE id=$1 AND status='VALID'`, cert.ID, actorID, strings.TrimSpace(reason))
	if err != nil {
		return Certificate{}, err
	}
	_, err = tx.Exec(ctx, `INSERT INTO audit_logs(actor_user_id,action,resource_type,resource_id,reason,before_state,after_state) VALUES($1,'certificates.revoked','certificate',$2,$3,jsonb_build_object('credentialId',$4,'status','VALID'),jsonb_build_object('credentialId',$4,'status','REVOKED'))`, actorID, cert.ID, strings.TrimSpace(reason), cert.CredentialID)
	if err != nil {
		return Certificate{}, err
	}
	cert.Status = "REVOKED"
	if err = tx.Commit(ctx); err != nil {
		return Certificate{}, err
	}
	return cert, nil
}

// ReissueCertificate creates a new credential for a revoked completion without charging the learner again.
func (r *Repository) ReissueCertificate(ctx context.Context, actorID, credentialID, reason string) (Certificate, error) {
	if strings.TrimSpace(reason) == "" {
		return Certificate{}, fmt.Errorf("reissue reason is required")
	}
	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return Certificate{}, err
	}
	defer tx.Rollback(ctx)
	var old Certificate
	err = tx.QueryRow(ctx, `SELECT id,credential_id,user_id,course_id,completion_id,status,issued_at,course_title_snapshot,recipient_name_snapshot FROM certificates WHERE credential_id=$1 FOR UPDATE`, credentialID).Scan(&old.ID, &old.CredentialID, &old.UserID, &old.CourseID, &old.CompletionID, &old.Status, &old.IssuedAt, &old.CourseTitle, &old.LearnerName)
	if err == pgx.ErrNoRows {
		return Certificate{}, ErrNotFound
	}
	if err != nil {
		return Certificate{}, err
	}
	if old.Status != "REVOKED" {
		return Certificate{}, ErrConflict
	}
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, old.CompletionID); err != nil {
		return Certificate{}, err
	}
	var validID string
	err = tx.QueryRow(ctx, `SELECT id FROM certificates WHERE completion_id=$1 AND status='VALID' LIMIT 1`, old.CompletionID).Scan(&validID)
	if err == nil {
		return Certificate{}, ErrConflict
	}
	if err != pgx.ErrNoRows {
		return Certificate{}, err
	}
	credential, err := newCredentialID()
	if err != nil {
		return Certificate{}, err
	}
	var cert Certificate
	err = tx.QueryRow(ctx, `INSERT INTO certificates(credential_id,user_id,course_id,completion_id,replaces_certificate_id,recipient_name_snapshot,course_title_snapshot,status,issued_at) VALUES($1,$2,$3,$4,$5,$6,$7,'VALID',now()) RETURNING id,credential_id,user_id,course_id,completion_id,status,issued_at`, credential, old.UserID, old.CourseID, old.CompletionID, old.ID, old.LearnerName, old.CourseTitle).Scan(&cert.ID, &cert.CredentialID, &cert.UserID, &cert.CourseID, &cert.CompletionID, &cert.Status, &cert.IssuedAt)
	if err != nil {
		return Certificate{}, err
	}
	cert.CourseTitle = old.CourseTitle
	cert.LearnerName = old.LearnerName
	_, err = tx.Exec(ctx, `UPDATE certificates SET status='REPLACED' WHERE id=$1 AND status='REVOKED'`, old.ID)
	if err != nil {
		return Certificate{}, err
	}
	_, err = tx.Exec(ctx, `INSERT INTO audit_logs(actor_user_id,action,resource_type,resource_id,reason,before_state,after_state) VALUES($1,'certificates.reissued','certificate',$2,$3,jsonb_build_object('replacesCredentialId',$4,'status','REVOKED'),jsonb_build_object('credentialId',$5,'status','VALID'))`, actorID, cert.ID, strings.TrimSpace(reason), old.CredentialID, cert.CredentialID)
	if err != nil {
		return Certificate{}, err
	}
	_, err = tx.Exec(ctx, `INSERT INTO audit_logs(actor_user_id,action,resource_type,resource_id,reason,before_state,after_state) VALUES($1,'certificates.replaced','certificate',$2,$3,jsonb_build_object('credentialId',$4,'status','REVOKED'),jsonb_build_object('credentialId',$4,'status','REPLACED'))`, actorID, old.ID, strings.TrimSpace(reason), old.CredentialID)
	if err != nil {
		return Certificate{}, err
	}
	if err = tx.Commit(ctx); err != nil {
		return Certificate{}, err
	}
	return cert, nil
}

// GetPaymentProfile returns the verified account email and stored billing country used for method eligibility.
func (r *Repository) GetPaymentProfile(ctx context.Context, userID string) (email, countryCode string, err error) {
	err = r.DB.QueryRow(ctx, `SELECT email, COALESCE(country_code,'') FROM users WHERE id=$1 AND status='ACTIVE'`, userID).Scan(&email, &countryCode)
	if err == pgx.ErrNoRows {
		return "", "", ErrNotFound
	}
	return
}

// UpdatePaymentCountry stores an ISO-3166-1 alpha-2 billing country for payment eligibility only.
func (r *Repository) UpdatePaymentCountry(ctx context.Context, userID, countryCode string) error {
	countryCode = strings.ToUpper(strings.TrimSpace(countryCode))
	if len(countryCode) != 2 || countryCode[0] < 'A' || countryCode[0] > 'Z' || countryCode[1] < 'A' || countryCode[1] > 'Z' {
		return fmt.Errorf("country code must be ISO-3166-1 alpha-2")
	}
	tag, err := r.DB.Exec(ctx, `UPDATE users SET country_code=$2,updated_at=now() WHERE id=$1 AND status='ACTIVE'`, userID, countryCode)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repository) AttachPaystackCheckout(ctx context.Context, orderID, reference, checkoutURL string) error {
	tag, err := r.DB.Exec(ctx, `UPDATE payments SET provider_checkout_request_id=$2,provider_checkout_url=$3,status='PENDING',updated_at=now() WHERE certificate_order_id=$1 AND provider='paystack' AND status IN ('CREATED','PENDING')`, orderID, reference, checkoutURL)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repository) ExistingPaystackCheckout(ctx context.Context, orderID string) (reference, checkoutURL string, err error) {
	err = r.DB.QueryRow(ctx, `SELECT provider_checkout_request_id,provider_checkout_url FROM payments WHERE certificate_order_id=$1 AND provider='paystack' AND status='PENDING' AND provider_checkout_request_id IS NOT NULL AND provider_checkout_url IS NOT NULL`, orderID).Scan(&reference, &checkoutURL)
	if err == pgx.ErrNoRows {
		return "", "", ErrNotFound
	}
	return
}

func (r *Repository) GetPaystackPaymentStatus(ctx context.Context, userID, reference string) (string, string, error) {
	var paymentStatus, orderStatus string
	err := r.DB.QueryRow(ctx, `SELECT p.status::text,o.status::text FROM payments p JOIN certificate_orders o ON o.id=p.certificate_order_id WHERE p.provider='paystack' AND p.provider_checkout_request_id=$1 AND o.user_id=$2`, reference, userID).Scan(&paymentStatus, &orderStatus)
	if err == pgx.ErrNoRows {
		return "", "", ErrNotFound
	}
	return paymentStatus, orderStatus, err
}

// MarkPaystackPaymentFailed records terminal unsuccessful checkout states without changing already-paid orders.
func (r *Repository) MarkPaystackPaymentFailed(ctx context.Context, reference string) error {
	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var paymentID, orderID string
	err = tx.QueryRow(ctx, `SELECT p.id,o.id FROM payments p JOIN certificate_orders o ON o.id=p.certificate_order_id WHERE p.provider='paystack' AND p.provider_checkout_request_id=$1 FOR UPDATE OF p,o`, reference).Scan(&paymentID, &orderID)
	if err == pgx.ErrNoRows {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `UPDATE payments SET status='FAILED',updated_at=now() WHERE id=$1 AND status IN ('CREATED','PENDING')`, paymentID); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `UPDATE certificate_orders SET status='FAILED',updated_at=now() WHERE id=$1 AND status='PENDING'`, orderID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
