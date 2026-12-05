-- Persist the hosted Paystack checkout URL so repeated learner requests reuse
-- the same provider transaction instead of creating duplicate payment prompts.
ALTER TABLE payments ADD COLUMN provider_checkout_url text;
