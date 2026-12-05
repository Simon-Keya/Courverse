package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/courverse/courverse-api/internal/certificates"
	"github.com/courverse/courverse-api/internal/config"
	"github.com/courverse/courverse-api/internal/httpapi"
	"github.com/gin-gonic/gin"
)

const maxWebhookBodyBytes = 1 << 20

// readWebhookPayload rejects oversized webhook bodies instead of silently
// truncating them before signature verification.
func readWebhookPayload(body io.Reader) ([]byte, error) {
	payload, err := io.ReadAll(io.LimitReader(body, maxWebhookBodyBytes+1))
	if err != nil {
		return nil, err
	}
	if len(payload) > maxWebhookBodyBytes {
		return nil, fmt.Errorf("webhook body exceeds %d bytes", maxWebhookBodyBytes)
	}
	return payload, nil
}

type CertificateHandler struct {
	Repo     *certificates.Repository
	Stripe   *certificates.StripeClient
	Paystack *certificates.PaystackClient
	Config   config.Config
}

func (h *CertificateHandler) Eligibility(c *gin.Context) {
	p, ok := httpapi.PrincipalFrom(c)
	if !ok {
		apiError(c, 401, "UNAUTHENTICATED", "Authentication required")
		return
	}
	courseID := c.Param("courseID")
	if !uuidPattern.MatchString(courseID) {
		apiError(c, 400, "INVALID_COURSE", "Invalid course identifier")
		return
	}
	el, err := h.Repo.GetEligibility(c.Request.Context(), p.UserID, courseID)
	if errors.Is(err, certificates.ErrNotEligible) {
		apiError(c, 403, "NOT_ELIGIBLE", "Complete the course before requesting a certificate")
		return
	}
	if errors.Is(err, certificates.ErrDisabled) {
		apiError(c, 403, "CERTIFICATES_DISABLED", "Certificates are disabled for this course")
		return
	}
	if err != nil {
		writeDBError(c, err, "ELIGIBILITY_FAILED")
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"eligible": el.Eligible, "certificateMode": el.CertificateMode,
		"priceMinor": el.PriceMinor, "currency": el.Currency,
		"completionId": el.CompletionID, "courseId": el.CourseID, "courseTitle": el.CourseTitle,
		"hasValidCertificate": el.HasValidCert, "credentialId": el.CredentialID,
		"pendingOrderId": el.PendingOrderID,
	})
}

func (h *CertificateHandler) IssueOrCheckout(c *gin.Context) {
	p, ok := httpapi.PrincipalFrom(c)
	if !ok {
		apiError(c, 401, "UNAUTHENTICATED", "Authentication required")
		return
	}
	courseID := c.Param("courseID")
	if !uuidPattern.MatchString(courseID) {
		apiError(c, 400, "INVALID_COURSE", "Invalid course identifier")
		return
	}
	el, err := h.Repo.GetEligibility(c.Request.Context(), p.UserID, courseID)
	if errors.Is(err, certificates.ErrNotEligible) {
		apiError(c, 403, "NOT_ELIGIBLE", "Complete the course before requesting a certificate")
		return
	}
	if errors.Is(err, certificates.ErrDisabled) {
		apiError(c, 403, "CERTIFICATES_DISABLED", "Certificates are disabled for this course")
		return
	}
	if err != nil {
		writeDBError(c, err, "ELIGIBILITY_FAILED")
		return
	}
	if el.HasValidCert {
		c.JSON(http.StatusOK, gin.H{"credentialId": el.CredentialID, "status": "VALID", "alreadyIssued": true})
		return
	}

	if el.CertificateMode == "FREE" {
		cert, err := h.Repo.IssueFree(c.Request.Context(), p.UserID, courseID)
		if err != nil {
			writeDBError(c, err, "ISSUE_FAILED")
			return
		}
		c.JSON(http.StatusCreated, gin.H{
			"credentialId": cert.CredentialID, "status": cert.Status,
			"issuedAt": cert.IssuedAt, "courseTitle": cert.CourseTitle, "paymentRequired": false,
		})
		return
	}

	var request struct {
		Provider    string `json:"provider"`
		PhoneNumber string `json:"phoneNumber"`
	}
	if c.Request.ContentLength > 0 {
		if err := c.ShouldBindJSON(&request); err != nil {
			apiError(c, 400, "INVALID_PAYMENT_REQUEST", "Invalid certificate payment request")
			return
		}
	}
	provider := strings.ToLower(strings.TrimSpace(request.Provider))
	email, countryCode, profileErr := h.Repo.GetPaymentProfile(c.Request.Context(), p.UserID)
	countryCode = strings.ToUpper(strings.TrimSpace(countryCode))
	if profileErr != nil {
		writeDBError(c, profileErr, "PAYMENT_PROFILE_FAILED")
		return
	}
	if countryCode == "" {
		apiError(c, 422, "BILLING_COUNTRY_REQUIRED", "Set your billing country before purchasing an optional certificate")
		return
	}
	stripeAllowed := h.stripeAllowedForCountryAndCurrency(countryCode, el.Currency)
	if provider == "" {
		if stripeAllowed {
			provider = "stripe"
		} else if countryCode == "KE" && h.Paystack != nil && h.Paystack.Enabled() {
			provider = "paystack"
		}
	}
	if provider == "paystack" {
		if countryCode != "KE" || !strings.EqualFold(strings.TrimSpace(el.Currency), "KES") {
			apiError(c, 403, "PAYSTACK_COUNTRY_UNAVAILABLE", "Paystack checkout is available only for eligible Kenyan certificate purchases")
			return
		}
		if h.Paystack == nil || !h.Paystack.Enabled() {
			apiError(c, 503, "PAYSTACK_UNAVAILABLE", "Kenyan payment methods are not configured")
			return
		}
		orderID, orderRef, amount, currency, orderErr := h.Repo.CreatePaidOrderForProvider(c.Request.Context(), p.UserID, courseID, "paystack")
		if errors.Is(orderErr, certificates.ErrConflict) {
			apiError(c, 409, "ALREADY_ISSUED", "A valid certificate already exists")
			return
		}
		if orderErr != nil {
			writeDBError(c, orderErr, "ORDER_FAILED")
			return
		}
		if existingReference, existingURL, existingErr := h.Repo.ExistingPaystackCheckout(c.Request.Context(), orderID); existingErr == nil {
			c.JSON(http.StatusOK, gin.H{"paymentRequired": true, "provider": "paystack", "orderId": orderID, "orderReference": orderRef, "checkoutUrl": existingURL, "reference": existingReference, "amountMinor": amount, "currency": currency, "paymentMethods": []string{"mpesa", "card"}})
			return
		} else if !errors.Is(existingErr, certificates.ErrNotFound) {
			writeDBError(c, existingErr, "PAYMENT_LOOKUP_FAILED")
			return
		}
		var paystackProvider certificates.PaymentProvider = h.Paystack
		checkout, checkoutErr := paystackProvider.CreateCheckout(c.Request.Context(), certificates.CheckoutRequest{OrderReference: orderRef, Email: email, Description: "Courverse course certificate", Currency: currency, AmountMinor: amount, Channels: []string{"card", "mobile_money"}, Metadata: map[string]string{"order_id": orderID, "user_id": p.UserID, "course_id": courseID, "completion_id": el.CompletionID}})
		if checkoutErr != nil {
			apiError(c, 502, "PAYSTACK_ERROR", "Could not initialize Paystack checkout")
			return
		}
		if err = h.Repo.AttachPaystackCheckout(c.Request.Context(), orderID, checkout.ID, checkout.URL); err != nil {
			writeDBError(c, err, "PAYMENT_ATTACH_FAILED")
			return
		}
		c.JSON(http.StatusOK, gin.H{"paymentRequired": true, "provider": "paystack", "orderId": orderID, "orderReference": orderRef, "checkoutUrl": checkout.URL, "reference": checkout.ID, "amountMinor": amount, "currency": currency, "paymentMethods": []string{"mpesa", "card"}})
		return
	}

	if provider != "stripe" {
		apiError(c, 400, "INVALID_PAYMENT_PROVIDER", "Unsupported payment provider")
		return
	}
	if !stripeAllowed {
		apiError(c, 403, "STRIPE_COUNTRY_UNAVAILABLE", "Stripe checkout is not enabled for your billing country")
		return
	}
	// PAID via Stripe
	if h.Stripe == nil || !h.Stripe.Enabled() {
		apiError(c, 503, "PAYMENTS_UNAVAILABLE", "Certificate payments are not configured")
		return
	}
	orderID, orderRef, amount, currency, err := h.Repo.CreatePaidOrder(c.Request.Context(), p.UserID, courseID)
	if errors.Is(err, certificates.ErrConflict) {
		apiError(c, 409, "ALREADY_ISSUED", "A valid certificate already exists")
		return
	}
	if err != nil {
		writeDBError(c, err, "ORDER_FAILED")
		return
	}
	var stripeProvider certificates.PaymentProvider = h.Stripe
	checkout, checkoutErr := stripeProvider.CreateCheckout(c.Request.Context(), certificates.CheckoutRequest{OrderReference: orderRef, Description: el.CourseTitle, Currency: currency, AmountMinor: amount, Metadata: map[string]string{
		"order_id": orderID, "user_id": p.UserID, "course_id": courseID, "completion_id": el.CompletionID,
	}})
	if checkoutErr != nil {
		apiError(c, 502, "STRIPE_ERROR", "Could not create Stripe Checkout session")
		return
	}
	sessionID, checkoutURL := checkout.ID, checkout.URL
	if err = h.Repo.AttachStripeSession(c.Request.Context(), orderID, sessionID); err != nil {
		writeDBError(c, err, "PAYMENT_ATTACH_FAILED")
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"paymentRequired": true, "provider": "stripe",
		"orderId": orderID, "orderReference": orderRef,
		"checkoutUrl": checkoutURL, "sessionId": sessionID,
		"amountMinor": amount, "currency": currency,
	})
}

func (h *CertificateHandler) Mine(c *gin.Context) {
	p, ok := httpapi.PrincipalFrom(c)
	if !ok {
		apiError(c, 401, "UNAUTHENTICATED", "Authentication required")
		return
	}
	list, err := h.Repo.ListMine(c.Request.Context(), p.UserID)
	if err != nil {
		writeDBError(c, err, "LIST_FAILED")
		return
	}
	items := make([]gin.H, 0, len(list))
	for _, cert := range list {
		items = append(items, gin.H{
			"id": cert.ID, "credentialId": cert.CredentialID, "courseId": cert.CourseID,
			"courseTitle": cert.CourseTitle, "status": cert.Status, "issuedAt": cert.IssuedAt,
			"learnerName": cert.LearnerName,
		})
	}
	c.JSON(http.StatusOK, gin.H{"certificates": items})
}

// Verify is public — no auth required.
func (h *CertificateHandler) Verify(c *gin.Context) {
	cred := c.Param("credentialId")
	if cred == "" || len(cred) > 64 {
		apiError(c, 400, "INVALID_CREDENTIAL", "Invalid credential identifier")
		return
	}
	cert, err := h.Repo.GetByCredential(c.Request.Context(), cred)
	if errors.Is(err, certificates.ErrNotFound) {
		apiError(c, 404, "NOT_FOUND", "Certificate not found")
		return
	}
	if err != nil {
		writeDBError(c, err, "VERIFY_FAILED")
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"credentialId": cert.CredentialID, "status": cert.Status,
		"courseTitle": cert.CourseTitle, "learnerName": cert.LearnerName,
		"issuedAt": cert.IssuedAt, "valid": cert.Status == "VALID",
	})
}

// StripeWebhook must NOT use the normal CSRF/auth stack for body consumption.
// Signature is verified with STRIPE_WEBHOOK_SECRET. Browser redirects are never trusted.
func (h *CertificateHandler) StripeWebhook(c *gin.Context) {
	if h.Stripe == nil || h.Stripe.WebhookSecret == "" {
		apiError(c, 503, "WEBHOOK_UNAVAILABLE", "Stripe webhook is not configured")
		return
	}
	payload, err := readWebhookPayload(c.Request.Body)
	if err != nil {
		apiError(c, http.StatusRequestEntityTooLarge, "WEBHOOK_BODY_TOO_LARGE", "Webhook body exceeds the 1 MiB limit")
		return
	}
	sig := c.GetHeader("Stripe-Signature")
	if err = certificates.VerifyWebhookSignature(payload, sig, h.Stripe.WebhookSecret, 5*time.Minute); err != nil {
		apiError(c, 400, "INVALID_SIGNATURE", "Webhook signature verification failed")
		return
	}

	var evt struct {
		ID   string          `json:"id"`
		Type string          `json:"type"`
		Data json.RawMessage `json:"data"`
	}
	if json.Unmarshal(payload, &evt) != nil || evt.ID == "" || evt.Type == "" {
		apiError(c, 400, "INVALID_EVENT", "Malformed Stripe event")
		return
	}

	var data struct {
		Object struct {
			ID                string `json:"id"`
			PaymentIntent     string `json:"payment_intent"`
			PaymentStatus     string `json:"payment_status"`
			AmountTotal       int64  `json:"amount_total"`
			Currency          string `json:"currency"`
			ClientReferenceID string `json:"client_reference_id"`
		} `json:"object"`
	}
	if len(evt.Data) > 0 {
		if err = json.Unmarshal(evt.Data, &data); err != nil {
			apiError(c, 400, "INVALID_EVENT", "Malformed Stripe event data")
			return
		}
	}
	err = h.Repo.ProcessStripeWebhookEvent(
		c.Request.Context(), evt.ID, evt.Type, payload,
		data.Object.ID, data.Object.PaymentIntent, data.Object.PaymentStatus,
		data.Object.AmountTotal, data.Object.Currency, data.Object.ClientReferenceID,
	)
	if errors.Is(err, certificates.ErrNotFound) {
		apiError(c, 404, "PAYMENT_NOT_FOUND", "No matching certificate payment was found")
		return
	}
	if errors.Is(err, certificates.ErrPaymentMismatch) {
		apiError(c, 400, "PAYMENT_MISMATCH", "Stripe payment details do not match the certificate order")
		return
	}
	if err != nil {
		writeDBError(c, err, "FULFIL_FAILED")
		return
	}
	c.JSON(http.StatusOK, gin.H{"received": true})
}

func (h *CertificateHandler) stripeAllowedForCountryAndCurrency(countryCode, currency string) bool {
	currency = strings.ToUpper(strings.TrimSpace(currency))
	countryCode = strings.ToUpper(strings.TrimSpace(countryCode))
	if h.Stripe == nil || !h.Stripe.Enabled() || len(strings.TrimSpace(h.Config.StripeEnabledCountries)) == 0 {
		return false
	}
	countryAllowed := false
	for _, code := range strings.Split(h.Config.StripeEnabledCountries, ",") {
		if strings.EqualFold(strings.TrimSpace(code), countryCode) {
			countryAllowed = true
			break
		}
	}
	if !countryAllowed || currency == "" || h.Config.StripeEnabledCurrencies == "" {
		return false
	}
	for _, code := range strings.Split(h.Config.StripeEnabledCurrencies, ",") {
		if strings.EqualFold(strings.TrimSpace(code), currency) {
			return true
		}
	}
	return false
}

func (h *CertificateHandler) PaymentMethods(c *gin.Context) {
	p, ok := httpapi.PrincipalFrom(c)
	if !ok {
		apiError(c, 401, "UNAUTHENTICATED", "Authentication required")
		return
	}
	_, country, err := h.Repo.GetPaymentProfile(c.Request.Context(), p.UserID)
	country = strings.ToUpper(strings.TrimSpace(country))
	if err != nil {
		writeDBError(c, err, "PAYMENT_PROFILE_FAILED")
		return
	}
	currency := strings.ToUpper(strings.TrimSpace(c.Query("currency")))
	certificateMode := ""
	priceMinor := int64(0)
	eligible := false
	hasValidCertificate := false
	if courseID := strings.TrimSpace(c.Query("courseId")); courseID != "" {
		if !uuidPattern.MatchString(courseID) {
			apiError(c, 400, "INVALID_COURSE", "Invalid course identifier")
			return
		}
		eligibility, eligibilityErr := h.Repo.GetEligibility(c.Request.Context(), p.UserID, courseID)
		currency = strings.ToUpper(strings.TrimSpace(eligibility.Currency))
		certificateMode = eligibility.CertificateMode
		priceMinor = eligibility.PriceMinor
		eligible = eligibilityErr == nil
		hasValidCertificate = eligibility.HasValidCert
		if eligibilityErr != nil && !errors.Is(eligibilityErr, certificates.ErrNotEligible) && !errors.Is(eligibilityErr, certificates.ErrDisabled) {
			writeDBError(c, eligibilityErr, "ELIGIBILITY_FAILED")
			return
		}
	}
	methods := make([]gin.H, 0, 2)
	if certificateMode != "FREE" && certificateMode != "DISABLED" && h.stripeAllowedForCountryAndCurrency(country, currency) {
		methods = append(methods, gin.H{"provider": "stripe", "label": "Stripe — international card checkout", "primary": true, "channels": []string{"card"}})
	}
	if certificateMode != "FREE" && certificateMode != "DISABLED" && country == "KE" && currency == "KES" && h.Paystack != nil && h.Paystack.Enabled() {
		methods = append(methods, gin.H{"provider": "paystack", "label": "Paystack — M-Pesa or card", "primary": len(methods) == 0, "channels": []string{"card", "mobile_money"}})
	}
	c.JSON(http.StatusOK, gin.H{"countryCode": country, "currency": currency, "certificateMode": certificateMode, "priceMinor": priceMinor, "eligible": eligible, "hasValidCertificate": hasValidCertificate, "methods": methods, "countryRequired": country == ""})
}

func (h *CertificateHandler) UpdatePaymentCountry(c *gin.Context) {
	p, ok := httpapi.PrincipalFrom(c)
	if !ok {
		apiError(c, 401, "UNAUTHENTICATED", "Authentication required")
		return
	}
	var in struct {
		CountryCode string `json:"countryCode"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		apiError(c, 400, "INVALID_COUNTRY", "A two-letter country code is required")
		return
	}
	if err := h.Repo.UpdatePaymentCountry(c.Request.Context(), p.UserID, in.CountryCode); err != nil {
		apiError(c, 400, "INVALID_COUNTRY", "Use a valid ISO country code")
		return
	}
	c.JSON(http.StatusOK, gin.H{"countryCode": strings.ToUpper(in.CountryCode)})
}

// PaystackWebhook verifies the raw-body signature, then independently verifies the transaction with Paystack.
func (h *CertificateHandler) PaystackWebhook(c *gin.Context) {
	if h.Paystack == nil || !h.Paystack.Enabled() {
		apiError(c, 503, "WEBHOOK_UNAVAILABLE", "Paystack webhook is not configured")
		return
	}
	payload, err := readWebhookPayload(c.Request.Body)
	if err != nil {
		apiError(c, http.StatusRequestEntityTooLarge, "WEBHOOK_BODY_TOO_LARGE", "Webhook body exceeds the 1 MiB limit")
		return
	}
	if !h.Paystack.VerifyWebhookSignature(payload, c.GetHeader("Paystack-Signature"), c.GetHeader("X-Paystack-Signature"), time.Now()) {
		apiError(c, 401, "INVALID_SIGNATURE", "Paystack webhook signature verification failed")
		return
	}
	var evt struct {
		Event string `json:"event"`
		Data  struct {
			ID        int64  `json:"id"`
			Reference string `json:"reference"`
			Status    string `json:"status"`
			Amount    int64  `json:"amount"`
			Currency  string `json:"currency"`
		} `json:"data"`
	}
	if err = json.Unmarshal(payload, &evt); err != nil || evt.Event == "" {
		apiError(c, 400, "INVALID_EVENT", "Malformed Paystack event")
		return
	}
	if evt.Event != "charge.success" {
		c.JSON(http.StatusOK, gin.H{"received": true, "ignored": true})
		return
	}
	if evt.Data.ID <= 0 || evt.Data.Reference == "" || evt.Data.Amount <= 0 || evt.Data.Currency == "" {
		apiError(c, 400, "INVALID_EVENT", "Paystack success event is missing transaction details")
		return
	}
	verifyCtx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	defer cancel()
	verified, err := h.Paystack.VerifyTransaction(verifyCtx, evt.Data.Reference)
	if err != nil {
		apiError(c, 503, "PAYSTACK_CONFIRMATION_PENDING", "Payment confirmation is pending; Paystack may retry the webhook")
		return
	}
	if verified.Status != "success" || verified.ID != evt.Data.ID || verified.Reference != evt.Data.Reference || verified.Amount != evt.Data.Amount || !strings.EqualFold(verified.Currency, evt.Data.Currency) {
		apiError(c, 400, "PAYMENT_MISMATCH", "Paystack verification did not match the webhook transaction")
		return
	}
	eventID := fmt.Sprintf("charge.success:%d", evt.Data.ID)
	err = h.Repo.ProcessPaystackWebhookEvent(c.Request.Context(), eventID, evt.Event, payload, evt.Data.Reference, strconv.FormatInt(verified.ID, 10), verified.Status, verified.Amount, verified.Currency, evt.Data.Reference)
	if errors.Is(err, certificates.ErrNotFound) {
		apiError(c, 404, "PAYMENT_NOT_FOUND", "No matching certificate order was found")
		return
	}
	if errors.Is(err, certificates.ErrPaymentMismatch) {
		apiError(c, 400, "PAYMENT_MISMATCH", "Paystack payment does not match the certificate order")
		return
	}
	if err != nil {
		writeDBError(c, err, "PAYSTACK_FULFILMENT_FAILED")
		return
	}
	c.JSON(http.StatusOK, gin.H{"received": true})
}

func (h *CertificateHandler) PaystackPaymentStatus(c *gin.Context) {
	p, ok := httpapi.PrincipalFrom(c)
	if !ok {
		apiError(c, 401, "UNAUTHENTICATED", "Authentication required")
		return
	}
	reference := c.Param("reference")
	if reference == "" || len(reference) > 128 {
		apiError(c, 400, "INVALID_REFERENCE", "Invalid payment reference")
		return
	}
	paymentStatus, orderStatus, err := h.Repo.GetPaystackPaymentStatus(c.Request.Context(), p.UserID, reference)
	if errors.Is(err, certificates.ErrNotFound) {
		apiError(c, 404, "PAYMENT_NOT_FOUND", "Payment not found")
		return
	}
	if err != nil {
		writeDBError(c, err, "PAYMENT_STATUS_FAILED")
		return
	}
	if paymentStatus == "PENDING" && h.Paystack != nil && h.Paystack.Enabled() {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()
		verified, verifyErr := h.Paystack.VerifyTransaction(ctx, reference)
		if verifyErr == nil && (verified.Status == "failed" || verified.Status == "abandoned") {
			if failErr := h.Repo.MarkPaystackPaymentFailed(ctx, reference); failErr != nil {
				writeDBError(c, failErr, "PAYSTACK_STATUS_UPDATE_FAILED")
				return
			}
			paymentStatus, orderStatus, err = h.Repo.GetPaystackPaymentStatus(ctx, p.UserID, reference)
			if err != nil {
				writeDBError(c, err, "PAYMENT_STATUS_FAILED")
				return
			}
		}
		if verifyErr == nil && verified.Status == "success" && verified.Reference == reference {
			payload, _ := json.Marshal(map[string]any{"event": "charge.success", "data": verified})
			eventID := fmt.Sprintf("charge.success:%d", verified.ID)
			if processErr := h.Repo.ProcessPaystackWebhookEvent(ctx, eventID, "charge.success", payload, reference, strconv.FormatInt(verified.ID, 10), verified.Status, verified.Amount, verified.Currency, reference); processErr != nil {
				writeDBError(c, processErr, "PAYSTACK_CONFIRMATION_FAILED")
				return
			}
			paymentStatus, orderStatus, err = h.Repo.GetPaystackPaymentStatus(ctx, p.UserID, reference)
			if err != nil {
				writeDBError(c, err, "PAYMENT_STATUS_FAILED")
				return
			}
		}
	}
	c.JSON(http.StatusOK, gin.H{"paymentStatus": paymentStatus, "orderStatus": orderStatus})
}

func (h *CertificateHandler) Revoke(c *gin.Context) {
	p, ok := httpapi.PrincipalFrom(c)
	if !ok {
		apiError(c, 401, "UNAUTHENTICATED", "Authentication required")
		return
	}
	credentialID := c.Param("credentialId")
	if credentialID == "" || len(credentialID) > 64 {
		apiError(c, 400, "INVALID_CREDENTIAL", "Invalid credential identifier")
		return
	}
	var request struct {
		Reason string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&request); err != nil || len(strings.TrimSpace(request.Reason)) < 10 || len(request.Reason) > 500 {
		apiError(c, 400, "INVALID_REASON", "Provide a reason between 10 and 500 characters")
		return
	}
	cert, err := h.Repo.RevokeCertificate(c.Request.Context(), p.UserID, credentialID, request.Reason)
	if errors.Is(err, certificates.ErrNotFound) {
		apiError(c, 404, "NOT_FOUND", "Certificate not found")
		return
	}
	if errors.Is(err, certificates.ErrConflict) {
		apiError(c, 409, "CERTIFICATE_STATE_CONFLICT", "Only a currently valid certificate can be revoked")
		return
	}
	if err != nil {
		writeDBError(c, err, "REVOKE_FAILED")
		return
	}
	c.JSON(http.StatusOK, gin.H{"credentialId": cert.CredentialID, "status": cert.Status, "courseTitle": cert.CourseTitle, "learnerName": cert.LearnerName})
}

func (h *CertificateHandler) Reissue(c *gin.Context) {
	p, ok := httpapi.PrincipalFrom(c)
	if !ok {
		apiError(c, 401, "UNAUTHENTICATED", "Authentication required")
		return
	}
	credentialID := c.Param("credentialId")
	if credentialID == "" || len(credentialID) > 64 {
		apiError(c, 400, "INVALID_CREDENTIAL", "Invalid credential identifier")
		return
	}
	var request struct {
		Reason string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&request); err != nil || len(strings.TrimSpace(request.Reason)) < 10 || len(request.Reason) > 500 {
		apiError(c, 400, "INVALID_REASON", "Provide a reason between 10 and 500 characters")
		return
	}
	cert, err := h.Repo.ReissueCertificate(c.Request.Context(), p.UserID, credentialID, request.Reason)
	if errors.Is(err, certificates.ErrNotFound) {
		apiError(c, 404, "NOT_FOUND", "Certificate not found")
		return
	}
	if errors.Is(err, certificates.ErrConflict) {
		apiError(c, 409, "CERTIFICATE_STATE_CONFLICT", "Only a revoked certificate with no active replacement can be reissued")
		return
	}
	if err != nil {
		writeDBError(c, err, "REISSUE_FAILED")
		return
	}
	c.JSON(http.StatusCreated, gin.H{"credentialId": cert.CredentialID, "status": cert.Status, "courseTitle": cert.CourseTitle, "learnerName": cert.LearnerName, "issuedAt": cert.IssuedAt, "replacesCredentialId": credentialID})
}

func (h *CertificateHandler) DownloadPDF(c *gin.Context) {
	cred := c.Param("credentialId")
	if cred == "" || len(cred) > 64 {
		apiError(c, 400, "INVALID_CREDENTIAL", "Invalid credential identifier")
		return
	}
	cert, err := h.Repo.GetByCredential(c.Request.Context(), cred)
	if errors.Is(err, certificates.ErrNotFound) {
		apiError(c, 404, "NOT_FOUND", "Certificate not found")
		return
	}
	if err != nil {
		writeDBError(c, err, "DOWNLOAD_FAILED")
		return
	}
	if cert.Status != "VALID" {
		apiError(c, 404, "NOT_FOUND", "Certificate is not valid")
		return
	}
	// Owner or public verify path: allow download for VALID certs (credential is unguessable)
	pdf := certificates.RenderCertificatePDF(cert.CredentialID, cert.LearnerName, cert.CourseTitle, cert.IssuedAt)
	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", `attachment; filename="`+cert.CredentialID+`.pdf"`)
	c.Data(http.StatusOK, "application/pdf", pdf)
}
