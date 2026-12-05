-- name: ListActiveCategories :many
SELECT c.id, c.parent_id, c.name, c.slug, c.description, c.sort_order, c.is_active
FROM categories c WHERE c.is_active = true ORDER BY c.sort_order, c.name;

-- name: GetCategoryByID :one
SELECT id, parent_id, name, slug, description, sort_order, is_active
FROM categories WHERE id = sqlc.arg(id);

-- name: GetCategoryBySlug :one
SELECT id, parent_id, name, slug, description, sort_order, is_active
FROM categories WHERE slug = sqlc.arg(slug);

-- name: ListPublishedCourses :many
SELECT co.id, co.slug, cv.id AS version_id, cv.title, cv.short_description, cv.description,
       cv.difficulty, cv.thumbnail_storage_key, cv.estimated_duration_minutes,
       cv.learning_outcomes, cv.prerequisites, cv.certificate_mode,
       cv.certificate_price_minor, cv.certificate_currency, cv.published_at
FROM courses co JOIN course_versions cv ON cv.id = co.current_published_version_id
WHERE co.current_published_version_id IS NOT NULL AND co.status <> 'ARCHIVED'
ORDER BY cv.published_at DESC NULLS LAST, cv.created_at DESC;

-- name: GetPublishedCourseBySlug :one
SELECT co.id, co.slug, cv.id AS version_id, cv.version_number, cv.title, cv.short_description,
       cv.description, cv.difficulty, cv.thumbnail_storage_key, cv.estimated_duration_minutes,
       cv.learning_outcomes, cv.prerequisites, cv.certificate_mode,
       cv.certificate_price_minor, cv.certificate_currency, cv.published_at
FROM courses co JOIN course_versions cv ON cv.id = co.current_published_version_id
WHERE co.slug = sqlc.arg(slug) AND co.current_published_version_id IS NOT NULL AND co.status <> 'ARCHIVED';

-- name: GetPublishedCourseByID :one
SELECT co.id, co.slug, cv.id AS version_id, cv.version_number, cv.title, cv.short_description,
       cv.description, cv.difficulty, cv.thumbnail_storage_key, cv.estimated_duration_minutes,
       cv.learning_outcomes, cv.prerequisites, cv.certificate_mode,
       cv.certificate_price_minor, cv.certificate_currency, cv.published_at
FROM courses co JOIN course_versions cv ON cv.id = co.current_published_version_id
WHERE co.id = sqlc.arg(course_id) AND co.current_published_version_id IS NOT NULL AND co.status <> 'ARCHIVED';

-- name: ListAssignedCourses :many
SELECT co.id, co.slug, co.status, cv.id AS version_id, cv.version_number, cv.title, cv.created_at
FROM courses co
JOIN LATERAL (SELECT * FROM course_versions WHERE course_id = co.id ORDER BY version_number DESC LIMIT 1) cv ON true
JOIN course_staff cs ON cs.course_id = co.id
WHERE cs.user_id = sqlc.arg(user_id)
ORDER BY cv.created_at DESC;

-- name: ListCourseStaff :many
SELECT cs.user_id, cs.assignment_role, cs.assigned_at,
       u.email, COALESCE(u.username, '') AS username,
       COALESCE(u.first_name, '') AS first_name, COALESCE(u.last_name, '') AS last_name
FROM course_staff cs
JOIN users u ON u.id = cs.user_id
WHERE cs.course_id = sqlc.arg(course_id)
ORDER BY cs.assignment_role, u.email;

-- name: ListCourseReviewEvents :many
SELECT id, course_id, course_version_id, actor_user_id, action, message, created_at
FROM course_review_events WHERE course_id = sqlc.arg(course_id) ORDER BY created_at DESC;

-- name: ListCourseReviewHistory :many
SELECT id, course_version_id, actor_user_id, action, message, created_at
FROM course_review_events WHERE course_id = sqlc.arg(course_id)
ORDER BY created_at DESC;

-- name: ListPublishedCourseCategories :many
SELECT c.id, c.name, c.slug
FROM course_version_categories cvc
JOIN categories c ON c.id = cvc.category_id
WHERE cvc.course_version_id = sqlc.arg(course_version_id) AND c.is_active
ORDER BY c.sort_order, c.name;

-- name: ListCourseModules :many
SELECT id, course_version_id, title, description, sort_order, is_required
FROM course_modules
WHERE course_version_id = sqlc.arg(course_version_id)
ORDER BY sort_order;

-- name: ListModuleLessons :many
SELECT l.id, l.module_id, l.slug, l.sort_order, l.is_required,
       lv.id AS version_id, lv.title, lv.lesson_type, lv.estimated_duration_minutes
FROM lessons l
JOIN LATERAL (
  SELECT * FROM lesson_versions WHERE lesson_id = l.id ORDER BY version_number DESC LIMIT 1
) lv ON true
WHERE l.module_id = sqlc.arg(module_id)
ORDER BY l.sort_order;

-- name: GetCourseAsset :one
SELECT id, course_id, uploaded_by, storage_key, original_name, mime_type, size_bytes,
       checksum_sha256, status, expires_at, scanned_at, rejection_reason
FROM course_assets
WHERE id = sqlc.arg(asset_id);
