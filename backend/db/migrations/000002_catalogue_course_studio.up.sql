-- Stage 3: catalogue, internal course studio, review and immutable published snapshots.
ALTER TABLE course_versions
  ADD COLUMN published_at timestamptz,
  ADD COLUMN published_by uuid REFERENCES users(id) ON DELETE SET NULL;

-- Category membership is part of a course version so editing a draft never changes
-- the taxonomy of the currently published snapshot.
CREATE TABLE course_version_categories (
  course_version_id uuid NOT NULL REFERENCES course_versions(id) ON DELETE RESTRICT,
  category_id uuid NOT NULL REFERENCES categories(id) ON DELETE RESTRICT,
  PRIMARY KEY(course_version_id, category_id)
);
CREATE INDEX course_version_categories_category_idx ON course_version_categories(category_id, course_version_id);

CREATE OR REPLACE FUNCTION courverse_guard_category_tree() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE has_cycle boolean;
BEGIN
  IF NEW.parent_id IS NULL THEN RETURN NEW; END IF;
  IF NEW.parent_id = NEW.id THEN RAISE EXCEPTION 'category cannot be its own parent' USING ERRCODE='23514'; END IF;
  WITH RECURSIVE ancestors(id) AS (
    SELECT NEW.parent_id
    UNION ALL
    SELECT c.parent_id FROM categories c JOIN ancestors a ON c.id=a.id WHERE c.parent_id IS NOT NULL
  ) SELECT EXISTS(SELECT 1 FROM ancestors WHERE id=NEW.id) INTO has_cycle;
  IF has_cycle THEN RAISE EXCEPTION 'category hierarchy cannot contain a cycle' USING ERRCODE='23514'; END IF;
  RETURN NEW;
END $$;
CREATE TRIGGER categories_parent_cycle_guard BEFORE INSERT OR UPDATE OF parent_id ON categories
FOR EACH ROW EXECUTE FUNCTION courverse_guard_category_tree();

CREATE OR REPLACE FUNCTION courverse_guard_published_category_membership() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE version_id uuid;
BEGIN
  IF TG_OP IN ('UPDATE','DELETE') THEN version_id := OLD.course_version_id; END IF;
  IF TG_OP IN ('INSERT','UPDATE') THEN
    IF EXISTS (SELECT 1 FROM course_versions cv WHERE cv.id=NEW.course_version_id AND cv.published_at IS NOT NULL) THEN
      RAISE EXCEPTION 'published course categories are immutable; create a new draft version' USING ERRCODE='55000';
    END IF;
  END IF;
  IF version_id IS NOT NULL AND EXISTS (SELECT 1 FROM course_versions cv WHERE cv.id=version_id AND cv.published_at IS NOT NULL) THEN
    RAISE EXCEPTION 'published course categories are immutable; create a new draft version' USING ERRCODE='55000';
  END IF;
  IF TG_OP='DELETE' THEN RETURN OLD; END IF;
  RETURN NEW;
END $$;
CREATE TRIGGER course_version_categories_immutable BEFORE INSERT OR UPDATE OR DELETE ON course_version_categories
FOR EACH ROW EXECUTE FUNCTION courverse_guard_published_category_membership();
INSERT INTO course_version_categories(course_version_id, category_id)
SELECT COALESCE(co.current_published_version_id, latest.id), cc.category_id
FROM courses co
JOIN LATERAL (SELECT id FROM course_versions WHERE course_id=co.id ORDER BY version_number DESC LIMIT 1) latest ON true
JOIN course_categories cc ON cc.course_id=co.id
ON CONFLICT DO NOTHING;

-- Preserve any pre-existing live pointer as a published immutable snapshot.
UPDATE course_versions cv
SET published_at=COALESCE(cv.published_at,cv.created_at,now()), published_by=co.created_by
FROM courses co
WHERE co.current_published_version_id=cv.id AND cv.published_at IS NULL;

ALTER TABLE categories
  ADD CONSTRAINT categories_slug_format CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
  ADD CONSTRAINT categories_name_nonempty CHECK (length(trim(name)) BETWEEN 2 AND 120);

ALTER TABLE courses
  ADD CONSTRAINT courses_slug_format CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$');

CREATE TABLE course_review_events (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  course_id uuid NOT NULL REFERENCES courses(id) ON DELETE RESTRICT,
  course_version_id uuid NOT NULL REFERENCES course_versions(id) ON DELETE RESTRICT,
  actor_user_id uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
  action text NOT NULL CHECK (action IN ('SUBMITTED','CHANGES_REQUESTED','APPROVED','PUBLISHED','ARCHIVED')),
  message text,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX course_review_events_course_idx ON course_review_events(course_id, created_at DESC);
CREATE INDEX course_review_events_actor_idx ON course_review_events(actor_user_id, created_at DESC);

CREATE TABLE course_assets (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  course_id uuid NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
  uploaded_by uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
  storage_key text NOT NULL UNIQUE,
  original_name text NOT NULL,
  mime_type text NOT NULL,
  size_bytes bigint NOT NULL CHECK (size_bytes > 0 AND size_bytes <= 52428800),
  checksum_sha256 char(64),
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX course_assets_course_idx ON course_assets(course_id, created_at DESC);

INSERT INTO permissions(code,description) VALUES
 ('categories.manage','Create and manage catalogue categories'),
 ('courses.assign_staff','Assign internal staff to courses')
ON CONFLICT(code) DO NOTHING;
INSERT INTO role_permissions(role_id,permission_id)
SELECT r.id,p.id FROM roles r CROSS JOIN permissions p
WHERE r.code IN ('SUPER_ADMIN','ADMIN') AND p.code IN ('categories.manage','courses.assign_staff')
ON CONFLICT DO NOTHING;

-- A published version and its descendants are immutable. Corrections require a new draft version.
CREATE OR REPLACE FUNCTION courverse_reject_published_version_mutation() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE old_version_id uuid;
DECLARE new_version_id uuid;
BEGIN
  IF TG_OP = 'INSERT' AND TG_TABLE_NAME = 'course_versions' AND NEW.published_at IS NOT NULL THEN
    RAISE EXCEPTION 'published course versions must be created through the publish workflow';
  END IF;

  IF TG_OP IN ('UPDATE','DELETE') THEN
    IF TG_TABLE_NAME = 'course_versions' THEN
      old_version_id := OLD.id;
    ELSIF TG_TABLE_NAME = 'course_modules' THEN
      old_version_id := OLD.course_version_id;
    ELSIF TG_TABLE_NAME = 'lessons' THEN
      SELECT m.course_version_id INTO old_version_id FROM course_modules m WHERE m.id = OLD.module_id;
    ELSIF TG_TABLE_NAME = 'lesson_versions' THEN
      SELECT m.course_version_id INTO old_version_id FROM lessons l JOIN course_modules m ON m.id=l.module_id WHERE l.id=OLD.lesson_id;
    ELSIF TG_TABLE_NAME = 'lesson_resources' THEN
      SELECT m.course_version_id INTO old_version_id FROM lesson_versions lv JOIN lessons l ON l.id=lv.lesson_id JOIN course_modules m ON m.id=l.module_id WHERE lv.id=OLD.lesson_version_id;
    END IF;
  END IF;

  IF TG_OP IN ('INSERT','UPDATE') THEN
    IF TG_TABLE_NAME = 'course_versions' THEN
      new_version_id := NEW.id;
    ELSIF TG_TABLE_NAME = 'course_modules' THEN
      new_version_id := NEW.course_version_id;
    ELSIF TG_TABLE_NAME = 'lessons' THEN
      SELECT m.course_version_id INTO new_version_id FROM course_modules m WHERE m.id=NEW.module_id;
    ELSIF TG_TABLE_NAME = 'lesson_versions' THEN
      SELECT m.course_version_id INTO new_version_id FROM lessons l JOIN course_modules m ON m.id=l.module_id WHERE l.id=NEW.lesson_id;
    ELSIF TG_TABLE_NAME = 'lesson_resources' THEN
      SELECT m.course_version_id INTO new_version_id FROM lesson_versions lv JOIN lessons l ON l.id=lv.lesson_id JOIN course_modules m ON m.id=l.module_id WHERE lv.id=NEW.lesson_version_id;
    END IF;
  END IF;

  IF (old_version_id IS NOT NULL AND EXISTS (SELECT 1 FROM course_versions cv WHERE cv.id=old_version_id AND cv.published_at IS NOT NULL))
     OR (new_version_id IS NOT NULL AND EXISTS (SELECT 1 FROM course_versions cv WHERE cv.id=new_version_id AND cv.published_at IS NOT NULL)) THEN
    RAISE EXCEPTION 'published course content is immutable; create a new draft version' USING ERRCODE='55000';
  END IF;
  IF TG_OP='DELETE' THEN RETURN OLD; END IF;
  RETURN NEW;
END $$;

CREATE TRIGGER course_versions_immutable BEFORE INSERT OR UPDATE OR DELETE ON course_versions
FOR EACH ROW EXECUTE FUNCTION courverse_reject_published_version_mutation();
CREATE TRIGGER course_modules_immutable BEFORE INSERT OR UPDATE OR DELETE ON course_modules
FOR EACH ROW EXECUTE FUNCTION courverse_reject_published_version_mutation();
CREATE TRIGGER lessons_immutable BEFORE INSERT OR UPDATE OR DELETE ON lessons
FOR EACH ROW EXECUTE FUNCTION courverse_reject_published_version_mutation();
CREATE TRIGGER lesson_versions_immutable BEFORE INSERT OR UPDATE OR DELETE ON lesson_versions
FOR EACH ROW EXECUTE FUNCTION courverse_reject_published_version_mutation();
CREATE TRIGGER lesson_resources_immutable BEFORE INSERT OR UPDATE OR DELETE ON lesson_resources
FOR EACH ROW EXECUTE FUNCTION courverse_reject_published_version_mutation();

-- The published pointer must refer to a version already marked as published.
CREATE OR REPLACE FUNCTION courverse_validate_published_course_pointer() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF NEW.current_published_version_id IS NOT NULL AND NOT EXISTS (
    SELECT 1 FROM course_versions cv WHERE cv.id=NEW.current_published_version_id AND cv.course_id=NEW.id AND cv.published_at IS NOT NULL
  ) THEN
    RAISE EXCEPTION 'current published version must be an immutable published version';
  END IF;
  RETURN NEW;
END $$;
CREATE TRIGGER courses_published_pointer_guard BEFORE INSERT OR UPDATE OF current_published_version_id ON courses
FOR EACH ROW EXECUTE FUNCTION courverse_validate_published_course_pointer();
