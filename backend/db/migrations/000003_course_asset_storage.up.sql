ALTER TABLE course_assets
  ADD COLUMN status text NOT NULL DEFAULT 'UPLOADING'
    CHECK (status IN ('UPLOADING','VERIFYING','AVAILABLE','REJECTED','EXPIRED')),
  ADD COLUMN expires_at timestamptz NOT NULL DEFAULT (now() + interval '15 minutes'),
  ADD COLUMN scanned_at timestamptz,
  ADD COLUMN rejection_reason text;

-- Any pre-existing asset metadata has not passed the new scanner pipeline.
UPDATE course_assets SET status='REJECTED', rejection_reason='legacy asset requires re-upload', expires_at=now()
WHERE status='UPLOADING';

ALTER TABLE course_assets ADD CONSTRAINT course_assets_available_scan_check
  CHECK (status <> 'AVAILABLE' OR (scanned_at IS NOT NULL AND checksum_sha256 IS NOT NULL));
CREATE INDEX course_assets_status_expiry_idx ON course_assets(status, expires_at);
ALTER TABLE lesson_resources ADD COLUMN asset_id uuid REFERENCES course_assets(id) ON DELETE RESTRICT;
CREATE INDEX lesson_resources_storage_key_idx ON lesson_resources(storage_key) WHERE storage_key IS NOT NULL;

-- Only fully verified and malware-scanned assets can be referenced by lesson content.
CREATE OR REPLACE FUNCTION courverse_require_available_course_asset() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF NEW.resource_type IN ('FILE','IMAGE') AND NOT EXISTS (
    SELECT 1 FROM course_assets ca
    WHERE ca.id = NEW.asset_id AND ca.storage_key = NEW.storage_key AND ca.status = 'AVAILABLE' AND ca.scanned_at IS NOT NULL AND ca.checksum_sha256 IS NOT NULL
  ) THEN
    RAISE EXCEPTION 'lesson resources must reference an available, scanned course asset';
  END IF;
  RETURN NEW;
END;
$$;
CREATE TRIGGER lesson_resource_available_asset
  BEFORE INSERT OR UPDATE OF storage_key, resource_type, asset_id ON lesson_resources
  FOR EACH ROW EXECUTE FUNCTION courverse_require_available_course_asset();
