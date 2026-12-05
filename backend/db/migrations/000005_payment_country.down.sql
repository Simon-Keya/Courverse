ALTER TABLE users DROP CONSTRAINT IF EXISTS users_country_code_format;
ALTER TABLE users DROP COLUMN IF EXISTS country_code;
