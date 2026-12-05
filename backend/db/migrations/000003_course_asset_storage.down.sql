DROP TRIGGER IF EXISTS lesson_resource_available_asset ON lesson_resources;
DROP FUNCTION IF EXISTS courverse_require_available_course_asset();
DROP INDEX IF EXISTS lesson_resources_storage_key_idx;
ALTER TABLE lesson_resources DROP COLUMN IF EXISTS asset_id;
DROP INDEX IF EXISTS course_assets_status_expiry_idx;
ALTER TABLE course_assets DROP CONSTRAINT IF EXISTS course_assets_available_scan_check;
ALTER TABLE course_assets
  DROP COLUMN IF EXISTS rejection_reason,
  DROP COLUMN IF EXISTS scanned_at,
  DROP COLUMN IF EXISTS expires_at,
  DROP COLUMN IF EXISTS status;
