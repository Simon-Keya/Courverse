-- Store a learner-selected billing country for payment-method eligibility.
-- This field never gates free course enrolment or learning access.
ALTER TABLE users ADD COLUMN country_code char(2);
ALTER TABLE users ADD CONSTRAINT users_country_code_format CHECK (country_code IS NULL OR country_code ~ '^[A-Z]{2}$');
