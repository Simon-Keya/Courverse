-- Courverse Stage 2 initial PostgreSQL schema. Derived from the Stage 1 architecture baseline.
-- Apply only to a new Courverse database after reviewing the migration in staging.
-- gen_random_uuid() is built into PostgreSQL 17; no extension installation is required.

CREATE TYPE course_status AS ENUM ('DRAFT','IN_REVIEW','CHANGES_REQUESTED','APPROVED','PUBLISHED','ARCHIVED');
CREATE TYPE course_access_mode AS ENUM ('FREE','PAID'); -- PAID reserved; disabled at launch
CREATE TYPE certificate_mode AS ENUM ('DISABLED','FREE','PAID');
CREATE TYPE enrollment_status AS ENUM ('ACTIVE','COMPLETED','DROPPED','SUSPENDED');
CREATE TYPE assessment_attempt_status AS ENUM ('IN_PROGRESS','SUBMITTED','GRADED','EXPIRED','VOIDED');
CREATE TYPE order_status AS ENUM ('PENDING','PAID','FAILED','CANCELLED','EXPIRED','REFUNDED');
CREATE TYPE payment_status AS ENUM ('CREATED','PENDING','SUCCEEDED','FAILED','CANCELLED','EXPIRED');
CREATE TYPE certificate_status AS ENUM ('VALID','REVOKED','REPLACED');
CREATE TYPE outbox_status AS ENUM ('PENDING','PROCESSING','DELIVERED','DEAD');

CREATE TABLE users (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  email text NOT NULL,
  email_normalized text GENERATED ALWAYS AS (lower(trim(email))) STORED,
  username text,
  password_hash text NOT NULL,
  first_name text,
  last_name text,
  display_name text,
  avatar_storage_key text,
  bio text,
  email_verified_at timestamptz,
  status text NOT NULL DEFAULT 'ACTIVE' CHECK (status IN ('ACTIVE','SUSPENDED','DEACTIVATED')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE(email_normalized),
  UNIQUE(username)
);

CREATE TABLE sessions (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
  refresh_token_hash text NOT NULL UNIQUE,
  token_family_id uuid NOT NULL,
  expires_at timestamptz NOT NULL,
  revoked_at timestamptz,
  replaced_by_session_id uuid REFERENCES sessions(id) ON DELETE SET NULL,
  user_agent text,
  ip_address inet,
  created_at timestamptz NOT NULL DEFAULT now(),
  last_used_at timestamptz
);
CREATE INDEX sessions_user_active_idx ON sessions(user_id, expires_at DESC) WHERE revoked_at IS NULL;
CREATE INDEX sessions_token_family_idx ON sessions(token_family_id);

CREATE TABLE email_verification_tokens (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(), user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  token_hash text NOT NULL UNIQUE, expires_at timestamptz NOT NULL, consumed_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE password_reset_tokens (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(), user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  token_hash text NOT NULL UNIQUE, expires_at timestamptz NOT NULL, consumed_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE roles (id uuid PRIMARY KEY DEFAULT gen_random_uuid(), code text NOT NULL UNIQUE, name text NOT NULL, is_system boolean NOT NULL DEFAULT true);
CREATE TABLE permissions (id uuid PRIMARY KEY DEFAULT gen_random_uuid(), code text NOT NULL UNIQUE, description text NOT NULL);
CREATE TABLE user_roles (
  user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  role_id uuid NOT NULL REFERENCES roles(id) ON DELETE RESTRICT,
  assigned_by uuid REFERENCES users(id) ON DELETE SET NULL,
  assigned_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY(user_id, role_id)
);
CREATE TABLE role_permissions (
  role_id uuid NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
  permission_id uuid NOT NULL REFERENCES permissions(id) ON DELETE CASCADE,
  PRIMARY KEY(role_id, permission_id)
);

CREATE TABLE categories (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(), parent_id uuid REFERENCES categories(id) ON DELETE SET NULL,
  name text NOT NULL, slug text NOT NULL UNIQUE, description text, sort_order integer NOT NULL DEFAULT 0,
  is_active boolean NOT NULL DEFAULT true, created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE courses (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(), slug text NOT NULL UNIQUE,
  status course_status NOT NULL DEFAULT 'DRAFT', access_mode course_access_mode NOT NULL DEFAULT 'FREE',
  certificate_mode certificate_mode NOT NULL DEFAULT 'FREE', certificate_price_minor bigint NOT NULL DEFAULT 0,
  certificate_currency char(3) NOT NULL DEFAULT 'KES',
  current_published_version_id uuid,
  created_by uuid REFERENCES users(id) ON DELETE SET NULL,
  created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(),
  CHECK (certificate_price_minor >= 0),
  CHECK ((certificate_mode = 'PAID' AND certificate_price_minor > 0) OR (certificate_mode <> 'PAID' AND certificate_price_minor = 0)),
  CHECK (access_mode = 'FREE') -- launch guard; remove only in a later approved migration
);
CREATE TABLE course_versions (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(), course_id uuid NOT NULL REFERENCES courses(id) ON DELETE RESTRICT,
  version_number integer NOT NULL CHECK (version_number > 0), title text NOT NULL, short_description text,
  description text NOT NULL, difficulty text NOT NULL DEFAULT 'BEGINNER' CHECK (difficulty IN ('BEGINNER','INTERMEDIATE','ADVANCED','ALL_LEVELS')),
  thumbnail_storage_key text, estimated_duration_minutes integer NOT NULL DEFAULT 0 CHECK (estimated_duration_minutes >= 0),
  learning_outcomes jsonb NOT NULL DEFAULT '[]'::jsonb, prerequisites jsonb NOT NULL DEFAULT '[]'::jsonb,
  completion_policy jsonb NOT NULL DEFAULT '{"required_lessons":"all_required","required_assessments":"all_required_passed"}'::jsonb,
  certificate_mode certificate_mode NOT NULL DEFAULT 'FREE',
  certificate_price_minor bigint NOT NULL DEFAULT 0 CHECK (certificate_price_minor >= 0),
  certificate_currency char(3) NOT NULL DEFAULT 'KES',
  change_summary text, created_by uuid REFERENCES users(id) ON DELETE SET NULL,
  created_at timestamptz NOT NULL DEFAULT now(), UNIQUE(course_id, version_number), UNIQUE(id, course_id),
  CHECK ((certificate_mode = 'PAID' AND certificate_price_minor > 0) OR (certificate_mode <> 'PAID' AND certificate_price_minor = 0))
);
ALTER TABLE courses ADD CONSTRAINT courses_current_published_version_fk FOREIGN KEY(current_published_version_id, id) REFERENCES course_versions(id, course_id) DEFERRABLE INITIALLY DEFERRED;
CREATE TABLE course_categories (
  course_id uuid NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
  category_id uuid NOT NULL REFERENCES categories(id) ON DELETE RESTRICT,
  PRIMARY KEY(course_id, category_id)
);
CREATE TABLE course_staff (
  course_id uuid NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
  user_id uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
  assignment_role text NOT NULL CHECK (assignment_role IN ('AUTHOR','REVIEWER','MANAGER')),
  assigned_by uuid REFERENCES users(id) ON DELETE SET NULL,
  assigned_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY(course_id, user_id, assignment_role)
);
CREATE INDEX course_staff_user_idx ON course_staff(user_id, assignment_role);

CREATE TABLE course_modules (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(), course_version_id uuid NOT NULL REFERENCES course_versions(id) ON DELETE RESTRICT,
  title text NOT NULL, description text, sort_order integer NOT NULL DEFAULT 0,
  is_required boolean NOT NULL DEFAULT true, created_at timestamptz NOT NULL DEFAULT now(), UNIQUE(course_version_id, sort_order)
);
CREATE TABLE lessons (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(), module_id uuid NOT NULL REFERENCES course_modules(id) ON DELETE RESTRICT,
  slug text NOT NULL, sort_order integer NOT NULL DEFAULT 0, is_required boolean NOT NULL DEFAULT true,
  created_at timestamptz NOT NULL DEFAULT now(), UNIQUE(module_id, slug), UNIQUE(module_id, sort_order)
);
CREATE TABLE lesson_versions (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(), lesson_id uuid NOT NULL REFERENCES lessons(id) ON DELETE RESTRICT,
  version_number integer NOT NULL CHECK (version_number > 0), title text NOT NULL, summary text,
  lesson_type text NOT NULL CHECK (lesson_type IN ('READING','ARTICLE','TUTORIAL','CODE','RESOURCE','KNOWLEDGE_CHECK')),
  estimated_duration_minutes integer NOT NULL DEFAULT 0 CHECK (estimated_duration_minutes >= 0),
  content jsonb NOT NULL DEFAULT '{"schemaVersion":1,"blocks":[]}'::jsonb,
  created_by uuid REFERENCES users(id) ON DELETE SET NULL, created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE(lesson_id, version_number), UNIQUE(id, lesson_id)
);
CREATE TABLE lesson_resources (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(), lesson_version_id uuid NOT NULL REFERENCES lesson_versions(id) ON DELETE RESTRICT,
  resource_type text NOT NULL CHECK (resource_type IN ('FILE','LINK','IMAGE')),
  title text NOT NULL, storage_key text, external_url text, mime_type text, size_bytes bigint,
  created_at timestamptz NOT NULL DEFAULT now(),
  CHECK ((resource_type = 'LINK' AND external_url IS NOT NULL) OR (resource_type <> 'LINK' AND storage_key IS NOT NULL))
);

CREATE TABLE assessments (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(), course_version_id uuid NOT NULL REFERENCES course_versions(id) ON DELETE RESTRICT,
  module_id uuid REFERENCES course_modules(id) ON DELETE RESTRICT, lesson_id uuid REFERENCES lessons(id) ON DELETE RESTRICT,
  code text NOT NULL, is_required boolean NOT NULL DEFAULT true, created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE(course_version_id, code)
);
CREATE TABLE assessment_versions (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(), assessment_id uuid NOT NULL REFERENCES assessments(id) ON DELETE RESTRICT,
  version_number integer NOT NULL CHECK (version_number > 0), title text NOT NULL, instructions text,
  passing_score_percent numeric(5,2) NOT NULL DEFAULT 70 CHECK (passing_score_percent BETWEEN 0 AND 100),
  time_limit_seconds integer CHECK (time_limit_seconds IS NULL OR time_limit_seconds > 0),
  max_attempts integer CHECK (max_attempts IS NULL OR max_attempts > 0),
  answer_disclosure text NOT NULL DEFAULT 'AFTER_SUBMISSION' CHECK (answer_disclosure IN ('NEVER','AFTER_SUBMISSION','AFTER_PASS','AFTER_COURSE_COMPLETION')),
  created_at timestamptz NOT NULL DEFAULT now(), UNIQUE(assessment_id, version_number)
);
CREATE TABLE assessment_questions (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(), assessment_version_id uuid NOT NULL REFERENCES assessment_versions(id) ON DELETE RESTRICT,
  question_type text NOT NULL CHECK (question_type IN ('SINGLE_CHOICE','MULTI_SELECT','TRUE_FALSE','SHORT_ANSWER')),
  prompt jsonb NOT NULL, points numeric(8,2) NOT NULL DEFAULT 1 CHECK (points > 0), sort_order integer NOT NULL DEFAULT 0,
  UNIQUE(assessment_version_id, sort_order)
);
CREATE TABLE assessment_options (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(), question_id uuid NOT NULL REFERENCES assessment_questions(id) ON DELETE RESTRICT,
  option_body jsonb NOT NULL, sort_order integer NOT NULL DEFAULT 0, UNIQUE(question_id, sort_order)
);
CREATE TABLE assessment_answer_keys (
  question_id uuid PRIMARY KEY REFERENCES assessment_questions(id) ON DELETE RESTRICT,
  answer_key jsonb NOT NULL, explanation jsonb, grading_rubric jsonb
);

CREATE TABLE enrollments (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(), user_id uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
  course_id uuid NOT NULL REFERENCES courses(id) ON DELETE RESTRICT,
  course_version_id uuid NOT NULL REFERENCES course_versions(id) ON DELETE RESTRICT,
  status enrollment_status NOT NULL DEFAULT 'ACTIVE', enrolled_at timestamptz NOT NULL DEFAULT now(),
  last_accessed_at timestamptz, created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE(user_id, course_id), UNIQUE(id, user_id), UNIQUE(id, user_id, course_id),
  FOREIGN KEY(course_version_id, course_id) REFERENCES course_versions(id, course_id) ON DELETE RESTRICT
);
CREATE INDEX enrollments_user_date_idx ON enrollments(user_id, enrolled_at DESC);
CREATE TABLE course_entitlements (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(), user_id uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
  course_id uuid NOT NULL REFERENCES courses(id) ON DELETE RESTRICT,
  enrollment_id uuid NOT NULL UNIQUE REFERENCES enrollments(id) ON DELETE RESTRICT,
  entitlement_type text NOT NULL DEFAULT 'FREE_ENROLLMENT' CHECK (entitlement_type IN ('FREE_ENROLLMENT','PAID_PURCHASE','ADMIN_GRANT')),
  granted_at timestamptz NOT NULL DEFAULT now(), revoked_at timestamptz,
  UNIQUE(user_id, course_id, entitlement_type),
  FOREIGN KEY(enrollment_id, user_id, course_id) REFERENCES enrollments(id, user_id, course_id) ON DELETE RESTRICT
);
CREATE TABLE lesson_progress (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(), enrollment_id uuid NOT NULL REFERENCES enrollments(id) ON DELETE RESTRICT,
  lesson_id uuid NOT NULL REFERENCES lessons(id) ON DELETE RESTRICT, lesson_version_id uuid NOT NULL REFERENCES lesson_versions(id) ON DELETE RESTRICT,
  status text NOT NULL DEFAULT 'NOT_STARTED' CHECK (status IN ('NOT_STARTED','IN_PROGRESS','COMPLETED')),
  time_spent_seconds integer NOT NULL DEFAULT 0 CHECK (time_spent_seconds >= 0), started_at timestamptz,
  completed_at timestamptz, updated_at timestamptz NOT NULL DEFAULT now(), UNIQUE(enrollment_id, lesson_id)
);
CREATE TABLE module_progress (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(), enrollment_id uuid NOT NULL REFERENCES enrollments(id) ON DELETE RESTRICT,
  module_id uuid NOT NULL REFERENCES course_modules(id) ON DELETE RESTRICT, completed_at timestamptz,
  UNIQUE(enrollment_id, module_id)
);
CREATE TABLE assessment_attempts (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(), user_id uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
  assessment_version_id uuid NOT NULL REFERENCES assessment_versions(id) ON DELETE RESTRICT,
  enrollment_id uuid NOT NULL REFERENCES enrollments(id) ON DELETE RESTRICT,
  status assessment_attempt_status NOT NULL DEFAULT 'IN_PROGRESS', attempt_number integer NOT NULL CHECK (attempt_number > 0),
  started_at timestamptz NOT NULL DEFAULT now(), submitted_at timestamptz, graded_at timestamptz,
  score_percent numeric(5,2) CHECK (score_percent IS NULL OR score_percent BETWEEN 0 AND 100), passed boolean,
  idempotency_key text, UNIQUE(enrollment_id, assessment_version_id, attempt_number), UNIQUE(user_id, idempotency_key),
  FOREIGN KEY(enrollment_id, user_id) REFERENCES enrollments(id, user_id) ON DELETE RESTRICT
);
CREATE TABLE assessment_responses (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(), attempt_id uuid NOT NULL REFERENCES assessment_attempts(id) ON DELETE RESTRICT,
  question_id uuid NOT NULL REFERENCES assessment_questions(id) ON DELETE RESTRICT,
  response jsonb NOT NULL, awarded_points numeric(8,2), feedback jsonb, UNIQUE(attempt_id, question_id)
);
CREATE TABLE course_completions (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(), user_id uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
  course_id uuid NOT NULL REFERENCES courses(id) ON DELETE RESTRICT,
  enrollment_id uuid NOT NULL REFERENCES enrollments(id) ON DELETE RESTRICT,
  course_version_id uuid NOT NULL REFERENCES course_versions(id) ON DELETE RESTRICT,
  policy_version integer NOT NULL DEFAULT 1, completed_at timestamptz NOT NULL DEFAULT now(),
  completion_snapshot jsonb NOT NULL, corrected_at timestamptz, corrected_by uuid REFERENCES users(id) ON DELETE SET NULL,
  correction_reason text, UNIQUE(user_id, course_id, policy_version),
  UNIQUE(id, user_id, course_id), UNIQUE(id, user_id),
  FOREIGN KEY(enrollment_id, user_id, course_id) REFERENCES enrollments(id, user_id, course_id) ON DELETE RESTRICT,
  FOREIGN KEY(course_version_id, course_id) REFERENCES course_versions(id, course_id) ON DELETE RESTRICT
);
CREATE TABLE learning_events (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(), user_id uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
  enrollment_id uuid NOT NULL REFERENCES enrollments(id) ON DELETE RESTRICT, event_type text NOT NULL,
  source_id uuid, occurred_at timestamptz NOT NULL DEFAULT now(), metadata jsonb NOT NULL DEFAULT '{}'::jsonb,
  idempotency_key text UNIQUE,
  FOREIGN KEY(enrollment_id, user_id) REFERENCES enrollments(id, user_id) ON DELETE RESTRICT
);

CREATE TABLE certificate_orders (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(), order_reference text NOT NULL UNIQUE,
  user_id uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
  completion_id uuid NOT NULL REFERENCES course_completions(id) ON DELETE RESTRICT,
  amount_minor bigint NOT NULL CHECK (amount_minor > 0), currency char(3) NOT NULL,
  status order_status NOT NULL DEFAULT 'PENDING', created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(),
  FOREIGN KEY(completion_id, user_id) REFERENCES course_completions(id, user_id) ON DELETE RESTRICT
);
CREATE UNIQUE INDEX certificate_orders_one_pending_idx ON certificate_orders(user_id, completion_id) WHERE status='PENDING';
CREATE UNIQUE INDEX certificate_orders_one_paid_idx ON certificate_orders(user_id, completion_id) WHERE status='PAID';
CREATE TABLE payments (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(), certificate_order_id uuid NOT NULL REFERENCES certificate_orders(id) ON DELETE RESTRICT,
  provider text NOT NULL, provider_checkout_request_id text, provider_transaction_id text,
  amount_minor bigint NOT NULL CHECK (amount_minor > 0), currency char(3) NOT NULL,
  status payment_status NOT NULL DEFAULT 'CREATED', idempotency_key text NOT NULL UNIQUE,
  created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE(provider, provider_transaction_id)
);
CREATE INDEX payments_order_idx ON payments(certificate_order_id, created_at DESC);
CREATE TABLE payment_events (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(), payment_id uuid REFERENCES payments(id) ON DELETE RESTRICT,
  provider text NOT NULL, provider_event_id text NOT NULL, event_type text NOT NULL,
  payload jsonb NOT NULL, received_at timestamptz NOT NULL DEFAULT now(), processed_at timestamptz,
  processing_error text, UNIQUE(provider, provider_event_id)
);
CREATE TABLE refunds (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(), payment_id uuid NOT NULL REFERENCES payments(id) ON DELETE RESTRICT,
  amount_minor bigint NOT NULL CHECK (amount_minor > 0), currency char(3) NOT NULL,
  reason text NOT NULL, status text NOT NULL CHECK (status IN ('REQUESTED','PROCESSING','SUCCEEDED','FAILED')),
  requested_by uuid REFERENCES users(id) ON DELETE SET NULL, created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE certificates (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(), credential_id text NOT NULL UNIQUE,
  user_id uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
  course_id uuid NOT NULL REFERENCES courses(id) ON DELETE RESTRICT,
  completion_id uuid NOT NULL REFERENCES course_completions(id) ON DELETE RESTRICT,
  certificate_order_id uuid UNIQUE REFERENCES certificate_orders(id) ON DELETE RESTRICT,
  recipient_name_snapshot text NOT NULL, course_title_snapshot text NOT NULL,
  status certificate_status NOT NULL DEFAULT 'VALID', pdf_storage_key text,
  issued_at timestamptz NOT NULL DEFAULT now(), revoked_at timestamptz, revoked_by uuid REFERENCES users(id) ON DELETE SET NULL,
  revocation_reason text, replaces_certificate_id uuid REFERENCES certificates(id) ON DELETE RESTRICT,
  FOREIGN KEY(completion_id, user_id, course_id) REFERENCES course_completions(id, user_id, course_id) ON DELETE RESTRICT
);
CREATE INDEX certificates_user_idx ON certificates(user_id, issued_at DESC);
CREATE UNIQUE INDEX certificates_one_valid_per_completion_idx ON certificates(completion_id) WHERE status='VALID';

-- Enforce free-vs-paid certificate fulfilment against the completion's immutable course version.
CREATE FUNCTION enforce_certificate_fulfilment() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
  v_mode certificate_mode;
  v_completion_user uuid;
  v_completion_course uuid;
  v_order_user uuid;
  v_order_completion uuid;
  v_order_status order_status;
BEGIN
  SELECT cv.certificate_mode, cc.user_id, cc.course_id
    INTO v_mode, v_completion_user, v_completion_course
    FROM course_completions cc
    JOIN course_versions cv ON cv.id = cc.course_version_id
   WHERE cc.id = NEW.completion_id;
  IF NOT FOUND OR v_completion_user <> NEW.user_id OR v_completion_course <> NEW.course_id THEN
    RAISE EXCEPTION 'certificate does not match its completion';
  END IF;
  IF v_mode = 'DISABLED' THEN
    RAISE EXCEPTION 'certificates are disabled for this course version';
  ELSIF v_mode = 'FREE' AND NEW.certificate_order_id IS NOT NULL THEN
    RAISE EXCEPTION 'free certificate must not reference a paid order';
  ELSIF v_mode = 'PAID' THEN
    IF NEW.certificate_order_id IS NULL THEN
      RAISE EXCEPTION 'paid certificate requires a paid certificate order';
    END IF;
    SELECT user_id, completion_id, status INTO v_order_user, v_order_completion, v_order_status
      FROM certificate_orders WHERE id = NEW.certificate_order_id;
    IF NOT FOUND OR v_order_user <> NEW.user_id OR v_order_completion <> NEW.completion_id OR v_order_status <> 'PAID' THEN
      RAISE EXCEPTION 'certificate order is not paid or does not match certificate owner/completion';
    END IF;
  END IF;
  RETURN NEW;
END;
$$;
CREATE TRIGGER certificates_fulfilment_guard BEFORE INSERT ON certificates
FOR EACH ROW EXECUTE FUNCTION enforce_certificate_fulfilment();

CREATE TABLE notifications (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(), user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  notification_type text NOT NULL, title text NOT NULL, body text NOT NULL, action_url text,
  metadata jsonb NOT NULL DEFAULT '{}'::jsonb, read_at timestamptz, created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX notifications_user_unread_idx ON notifications(user_id, created_at DESC) WHERE read_at IS NULL;
CREATE TABLE audit_logs (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(), actor_user_id uuid REFERENCES users(id) ON DELETE SET NULL,
  action text NOT NULL, resource_type text NOT NULL, resource_id uuid, reason text,
  before_state jsonb, after_state jsonb, request_id text, ip_address inet,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX audit_resource_idx ON audit_logs(resource_type, resource_id, created_at DESC);
CREATE TABLE xp_transactions (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(), user_id uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
  event_type text NOT NULL, source_event_id uuid, points integer NOT NULL CHECK (points > 0),
  idempotency_key text NOT NULL UNIQUE, created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE outbox_events (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(), event_type text NOT NULL, aggregate_type text NOT NULL,
  aggregate_id uuid NOT NULL, payload jsonb NOT NULL, status outbox_status NOT NULL DEFAULT 'PENDING',
  available_at timestamptz NOT NULL DEFAULT now(), attempts integer NOT NULL DEFAULT 0,
  locked_at timestamptz, delivered_at timestamptz, last_error text, created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX outbox_pending_idx ON outbox_events(available_at, created_at) WHERE status = 'PENDING';
CREATE INDEX outbox_processing_lease_idx ON outbox_events(locked_at) WHERE status = 'PROCESSING';

-- Seed minimum system roles. Permission assignments are a separate controlled seed migration.
INSERT INTO roles(code,name) VALUES
 ('SUPER_ADMIN','Super Administrator'),('ADMIN','Administrator'),('COURSE_AUTHOR','Course Author'),
 ('COURSE_REVIEWER','Course Reviewer'),('SUPPORT','Support Staff'),('LEARNER','Learner')
ON CONFLICT(code) DO NOTHING;

-- Least-privilege baseline. New permissions are added through reviewed migrations.
INSERT INTO permissions(code,description) VALUES
 ('identity.me','Read own account profile'),
 ('users.read','Read user directory'),('users.manage','Manage user accounts'),
 ('roles.manage','Assign staff roles and permissions'),
 ('courses.create','Create courses'),('courses.edit_assigned','Edit assigned courses'),
 ('courses.review','Review submitted courses'),('courses.publish','Publish approved courses'),
 ('courses.manage_all','Manage all courses'),('learners.manage','Manage learner support cases'),
 ('certificates.manage','Manage certificate issuance and revocation'),
 ('payments.read','View payment records'),('payments.reconcile','Reconcile payment records'),
 ('reports.read','View administration reports'),('audit.read','Read audit logs')
ON CONFLICT(code) DO NOTHING;
INSERT INTO role_permissions(role_id,permission_id)
SELECT r.id,p.id FROM roles r CROSS JOIN permissions p
WHERE r.code='SUPER_ADMIN'
ON CONFLICT DO NOTHING;
INSERT INTO role_permissions(role_id,permission_id)
SELECT r.id,p.id FROM roles r JOIN permissions p ON p.code IN
 ('identity.me','users.read','users.manage','courses.create','courses.edit_assigned','courses.review','courses.publish','courses.manage_all','learners.manage','certificates.manage','payments.read','payments.reconcile','reports.read','audit.read')
WHERE r.code='ADMIN' ON CONFLICT DO NOTHING;
INSERT INTO role_permissions(role_id,permission_id)
SELECT r.id,p.id FROM roles r JOIN permissions p ON p.code IN ('identity.me','courses.create','courses.edit_assigned')
WHERE r.code='COURSE_AUTHOR' ON CONFLICT DO NOTHING;
INSERT INTO role_permissions(role_id,permission_id)
SELECT r.id,p.id FROM roles r JOIN permissions p ON p.code IN ('identity.me','courses.review')
WHERE r.code='COURSE_REVIEWER' ON CONFLICT DO NOTHING;
INSERT INTO role_permissions(role_id,permission_id)
SELECT r.id,p.id FROM roles r JOIN permissions p ON p.code IN ('identity.me','users.read','learners.manage')
WHERE r.code='SUPPORT' ON CONFLICT DO NOTHING;
INSERT INTO role_permissions(role_id,permission_id)
SELECT r.id,p.id FROM roles r JOIN permissions p ON p.code='identity.me'
WHERE r.code='LEARNER' ON CONFLICT DO NOTHING;
