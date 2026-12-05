DROP TRIGGER IF EXISTS courses_published_pointer_guard ON courses;
DROP FUNCTION IF EXISTS courverse_validate_published_course_pointer();
DROP TRIGGER IF EXISTS lesson_resources_immutable ON lesson_resources;
DROP TRIGGER IF EXISTS lesson_versions_immutable ON lesson_versions;
DROP TRIGGER IF EXISTS lessons_immutable ON lessons;
DROP TRIGGER IF EXISTS course_modules_immutable ON course_modules;
DROP TRIGGER IF EXISTS course_versions_immutable ON course_versions;
DROP FUNCTION IF EXISTS courverse_reject_published_version_mutation();
DROP TRIGGER IF EXISTS course_version_categories_immutable ON course_version_categories;
DROP FUNCTION IF EXISTS courverse_guard_published_category_membership();
DROP TABLE IF EXISTS course_version_categories;
DROP TRIGGER IF EXISTS categories_parent_cycle_guard ON categories;
DROP FUNCTION IF EXISTS courverse_guard_category_tree();
DROP TABLE IF EXISTS course_assets;
DROP TABLE IF EXISTS course_review_events;
ALTER TABLE courses DROP CONSTRAINT IF EXISTS courses_slug_format;
ALTER TABLE categories DROP CONSTRAINT IF EXISTS categories_name_nonempty;
ALTER TABLE categories DROP CONSTRAINT IF EXISTS categories_slug_format;
ALTER TABLE course_versions DROP COLUMN IF EXISTS published_by;
ALTER TABLE course_versions DROP COLUMN IF EXISTS published_at;
DELETE FROM role_permissions rp USING roles r, permissions p
WHERE rp.role_id=r.id AND rp.permission_id=p.id
  AND r.code IN ('SUPER_ADMIN','ADMIN') AND p.code IN ('categories.manage','courses.assign_staff');
DELETE FROM permissions WHERE code IN ('categories.manage','courses.assign_staff');
