DROP TRIGGER IF EXISTS payments_match_certificate_order_guard ON payments;
DROP FUNCTION IF EXISTS enforce_payment_matches_certificate_order();
DROP INDEX IF EXISTS payments_provider_checkout_request_idx;
DROP INDEX IF EXISTS payments_one_provider_per_order_idx;
