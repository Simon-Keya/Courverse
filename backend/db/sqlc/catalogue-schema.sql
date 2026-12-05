-- sqlc schema overlay representing the database after migration 000002.
-- Runtime migration logic and PL/pgSQL triggers live in db/migrations/000002_catalogue_course_studio.up.sql.
ALTER TABLE course_versions
  ADD COLUMN published_at timestamptz,
  ADD COLUMN published_by uuid;

CREATE TABLE course_version_categories (
  course_version_id uuid NOT NULL REFERENCES course_versions(id) ON DELETE RESTRICT,
  category_id uuid NOT NULL REFERENCES categories(id) ON DELETE RESTRICT,
  PRIMARY KEY(course_version_id, category_id)
);
CREATE TABLE course_review_events (
  id uuid PRIMARY KEY,
  course_id uuid NOT NULL REFERENCES courses(id),
  course_version_id uuid NOT NULL REFERENCES course_versions(id),
  actor_user_id uuid NOT NULL REFERENCES users(id),
  action text NOT NULL,
  message text,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE course_assets (
  id uuid PRIMARY KEY,
  course_id uuid NOT NULL REFERENCES courses(id),
  uploaded_by uuid NOT NULL REFERENCES users(id),
  storage_key text NOT NULL UNIQUE,
  original_name text NOT NULL,
  mime_type text NOT NULL,
  size_bytes bigint NOT NULL,
  checksum_sha256 char(64),
  created_at timestamptz NOT NULL DEFAULT now()
);

-- Overlay for migration 000003 course asset lifecycle.
ALTER TABLE course_assets
  ADD COLUMN status text NOT NULL DEFAULT 'UPLOADING',
  ADD COLUMN expires_at timestamptz NOT NULL DEFAULT now(),
  ADD COLUMN scanned_at timestamptz,
  ADD COLUMN rejection_reason text;
ALTER TABLE lesson_resources ADD COLUMN asset_id uuid REFERENCES course_assets(id);
