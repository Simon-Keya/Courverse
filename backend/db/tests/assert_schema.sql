DO $$
DECLARE
  required_tables text[] := ARRAY['users','sessions','roles','permissions','user_roles','role_permissions','courses','course_versions','enrollments','course_entitlements','course_completions','certificate_orders','payments','certificates','outbox_events','audit_logs','course_review_events','course_assets','course_version_categories'];
  table_name text;
BEGIN
  FOREACH table_name IN ARRAY required_tables LOOP
    IF to_regclass('public.' || table_name) IS NULL THEN
      RAISE EXCEPTION 'required Courverse table missing: %', table_name;
    END IF;
  END LOOP;
  IF NOT EXISTS (SELECT 1 FROM roles WHERE code='LEARNER') THEN RAISE EXCEPTION 'LEARNER role seed missing'; END IF;
  IF NOT EXISTS (SELECT 1 FROM roles WHERE code='SUPER_ADMIN') THEN RAISE EXCEPTION 'SUPER_ADMIN role seed missing'; END IF;
  IF NOT EXISTS (SELECT 1 FROM permissions WHERE code='identity.me') THEN RAISE EXCEPTION 'permission seed missing'; END IF;
  IF NOT EXISTS (SELECT 1 FROM permissions WHERE code='courses.create') THEN RAISE EXCEPTION 'course author permission missing'; END IF;
  IF NOT EXISTS (SELECT 1 FROM permissions WHERE code='categories.manage') THEN RAISE EXCEPTION 'category management permission missing'; END IF;
  IF NOT EXISTS (SELECT 1 FROM permissions WHERE code='users.manage') THEN RAISE EXCEPTION 'user management permission missing'; END IF;
  IF NOT EXISTS (SELECT 1 FROM permissions WHERE code='roles.manage') THEN RAISE EXCEPTION 'role management permission missing'; END IF;
  IF NOT EXISTS (SELECT 1 FROM permissions WHERE code='payments.read') THEN RAISE EXCEPTION 'payment read permission missing'; END IF;
  IF NOT EXISTS (SELECT 1 FROM role_permissions rp JOIN roles r ON r.id=rp.role_id JOIN permissions p ON p.id=rp.permission_id WHERE r.code='SUPER_ADMIN' AND p.code='roles.manage') THEN RAISE EXCEPTION 'Super Administrator role-management permission missing'; END IF;
  IF EXISTS (SELECT 1 FROM role_permissions rp JOIN roles r ON r.id=rp.role_id JOIN permissions p ON p.id=rp.permission_id WHERE r.code='ADMIN' AND p.code='roles.manage') THEN RAISE EXCEPTION 'ADMIN must not receive roles.manage'; END IF;
  IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema='public' AND table_name='course_versions' AND column_name='published_at') THEN RAISE EXCEPTION 'published version timestamp missing'; END IF;
  IF NOT EXISTS (SELECT 1 FROM pg_trigger WHERE tgname='course_versions_immutable' AND NOT tgisinternal) THEN RAISE EXCEPTION 'published version immutability trigger missing'; END IF;
  IF NOT EXISTS (SELECT 1 FROM pg_trigger WHERE tgname='course_version_categories_immutable' AND NOT tgisinternal) THEN RAISE EXCEPTION 'version category immutability trigger missing'; END IF;
  IF NOT EXISTS (SELECT 1 FROM pg_indexes WHERE schemaname='public' AND indexname='certificate_orders_one_pending_idx') THEN RAISE EXCEPTION 'pending certificate order idempotency index missing'; END IF;
  IF NOT EXISTS (SELECT 1 FROM pg_indexes WHERE schemaname='public' AND indexname='certificates_one_valid_per_completion_idx') THEN RAISE EXCEPTION 'certificate issuance uniqueness index missing'; END IF;
  IF NOT EXISTS (SELECT 1 FROM pg_indexes WHERE schemaname='public' AND indexname='payments_status_created_idx') THEN RAISE EXCEPTION 'Stage 6 payment operations index missing'; END IF;
  IF NOT EXISTS (SELECT 1 FROM pg_indexes WHERE schemaname='public' AND indexname='audit_actor_created_idx') THEN RAISE EXCEPTION 'Stage 6 audit index missing'; END IF;
END $$;

DO $$ BEGIN
  IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='course_assets' AND column_name='status') THEN RAISE EXCEPTION 'course asset lifecycle migration missing'; END IF;
  IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='lesson_resources' AND column_name='asset_id') THEN RAISE EXCEPTION 'lesson asset reference migration missing'; END IF;
END $$;
