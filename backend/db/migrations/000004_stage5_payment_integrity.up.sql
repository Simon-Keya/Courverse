-- Stage 5: payment provider idempotency and order/payment consistency.
-- Multiple providers may be enabled for one certificate order, but each provider
-- may create at most one payment row for that order.
CREATE UNIQUE INDEX payments_one_provider_per_order_idx
    ON payments(certificate_order_id, provider);

-- A provider checkout/session identifier must resolve to exactly one payment.
CREATE UNIQUE INDEX payments_provider_checkout_request_idx
    ON payments(provider, provider_checkout_request_id)
    WHERE provider_checkout_request_id IS NOT NULL;

CREATE FUNCTION enforce_payment_matches_certificate_order() RETURNS trigger
LANGUAGE plpgsql AS $$
DECLARE
    v_amount bigint;
    v_currency char(3);
BEGIN
    SELECT amount_minor, currency
      INTO v_amount, v_currency
      FROM certificate_orders
     WHERE id = NEW.certificate_order_id;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'payment references an unknown certificate order';
    END IF;

    IF NEW.amount_minor <> v_amount OR upper(NEW.currency) <> upper(v_currency) THEN
        RAISE EXCEPTION 'payment amount/currency must match its certificate order';
    END IF;

    IF length(trim(NEW.currency)) <> 3 OR NEW.currency <> upper(NEW.currency) THEN
        RAISE EXCEPTION 'payment currency must be a three-letter uppercase code';
    END IF;

    RETURN NEW;
END;
$$;

CREATE TRIGGER payments_match_certificate_order_guard
BEFORE INSERT OR UPDATE OF certificate_order_id, amount_minor, currency
ON payments
FOR EACH ROW EXECUTE FUNCTION enforce_payment_matches_certificate_order();
