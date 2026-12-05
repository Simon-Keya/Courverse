package learning

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound      = errors.New("not found")
	ErrConflict      = errors.New("conflict")
	ErrForbidden     = errors.New("forbidden")
	ErrNotEligible   = errors.New("not eligible")
	ErrAlreadyExists = errors.New("already exists")
)

type Enrollment struct {
	ID, UserID, CourseID, CourseVersionID, Status string
	EnrolledAt, LastAccessedAt                    time.Time
	CourseTitle, CourseSlug                       string
	ProgressPercent                               float64
}

type LessonSummary struct {
	ID, ModuleID, Slug, Title, LessonType string
	SortOrder, ModuleSortOrder            int
	IsRequired                            bool
	EstimatedMinutes                      int
	ProgressStatus                        string
	CompletedAt                           *time.Time
}

type LessonDetail struct {
	ID, ModuleID, VersionID, Title, Summary, LessonType string
	Content                                             []byte
	EstimatedMinutes                                    int
	IsRequired                                          bool
	ProgressStatus                                      string
	Resources                                           []LessonResource
	PrevLessonID, NextLessonID                          *string
}

type LessonResource struct {
	ID, Type, Title, MimeType string
	SizeBytes                 *int64
	ExternalURL               *string
	AssetID                   *string
}

type CourseOutline struct {
	CourseID, CourseVersionID, Title, Slug, Status string
	Modules                                        []ModuleOutline
	ProgressPercent                                float64
	EnrollmentID                                   string
	Completed                                      bool
}

type ModuleOutline struct {
	ID, Title  string
	SortOrder  int
	IsRequired bool
	Lessons    []LessonSummary
}

type Repository struct{ DB *pgxpool.Pool }

// Enroll creates an ACTIVE enrollment + FREE_ENROLLMENT entitlement for a published free course.
// Duplicate enrolments are rejected. Certificate purchase is never required.
func (r *Repository) Enroll(ctx context.Context, userID, courseID string) (Enrollment, error) {
	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return Enrollment{}, err
	}
	defer tx.Rollback(ctx)

	var versionID, title, slug, status string
	var accessMode string
	err = tx.QueryRow(ctx, `
		SELECT co.id, co.slug, co.status, co.access_mode, co.current_published_version_id, cv.title
		FROM courses co
		JOIN course_versions cv ON cv.id = co.current_published_version_id
		WHERE co.id = $1 AND co.current_published_version_id IS NOT NULL AND co.status <> 'ARCHIVED'`, courseID).
		Scan(&courseID, &slug, &status, &accessMode, &versionID, &title)
	if err == pgx.ErrNoRows {
		return Enrollment{}, ErrNotFound
	}
	if err != nil {
		return Enrollment{}, err
	}
	if accessMode != "FREE" {
		return Enrollment{}, ErrNotEligible
	}

	var existing string
	err = tx.QueryRow(ctx, `SELECT id FROM enrollments WHERE user_id=$1 AND course_id=$2`, userID, courseID).Scan(&existing)
	if err == nil {
		return Enrollment{}, ErrAlreadyExists
	}
	if err != nil && err != pgx.ErrNoRows {
		return Enrollment{}, err
	}

	var enrollmentID string
	err = tx.QueryRow(ctx, `
		INSERT INTO enrollments(user_id, course_id, course_version_id, status)
		VALUES($1,$2,$3,'ACTIVE') RETURNING id`, userID, courseID, versionID).Scan(&enrollmentID)
	if err != nil {
		return Enrollment{}, err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO course_entitlements(user_id, course_id, enrollment_id, entitlement_type)
		VALUES($1,$2,$3,'FREE_ENROLLMENT')`, userID, courseID, enrollmentID)
	if err != nil {
		return Enrollment{}, err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO learning_events(user_id, enrollment_id, event_type, metadata)
		VALUES($1,$2,'ENROLLED','{"source":"learner"}'::jsonb)`, userID, enrollmentID)
	if err != nil {
		return Enrollment{}, err
	}

	if err = tx.Commit(ctx); err != nil {
		return Enrollment{}, err
	}

	return Enrollment{
		ID: enrollmentID, UserID: userID, CourseID: courseID, CourseVersionID: versionID,
		Status: "ACTIVE", EnrolledAt: time.Now().UTC(), CourseTitle: title, CourseSlug: slug,
	}, nil
}

func (r *Repository) ListMyEnrollments(ctx context.Context, userID string) ([]Enrollment, error) {
	rows, err := r.DB.Query(ctx, `
		SELECT e.id, e.user_id, e.course_id, e.course_version_id, e.status, e.enrolled_at,
		       COALESCE(e.last_accessed_at, e.enrolled_at),
		       cv.title, co.slug,
		       COALESCE((
		         SELECT ROUND(100.0 * COUNT(*) FILTER (WHERE lp.status='COMPLETED') / NULLIF(COUNT(*),0), 1)
		         FROM lessons l
		         JOIN course_modules m ON m.id = l.module_id
		         LEFT JOIN lesson_progress lp ON lp.lesson_id = l.id AND lp.enrollment_id = e.id
		         WHERE m.course_version_id = e.course_version_id
		       ), 0)
		FROM enrollments e
		JOIN courses co ON co.id = e.course_id
		JOIN course_versions cv ON cv.id = e.course_version_id
		WHERE e.user_id = $1 AND e.status IN ('ACTIVE','COMPLETED')
		ORDER BY COALESCE(e.last_accessed_at, e.enrolled_at) DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Enrollment
	for rows.Next() {
		var e Enrollment
		if err = rows.Scan(&e.ID, &e.UserID, &e.CourseID, &e.CourseVersionID, &e.Status, &e.EnrolledAt,
			&e.LastAccessedAt, &e.CourseTitle, &e.CourseSlug, &e.ProgressPercent); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *Repository) GetEnrollmentForUser(ctx context.Context, userID, courseID string) (Enrollment, error) {
	var e Enrollment
	err := r.DB.QueryRow(ctx, `
		SELECT e.id, e.user_id, e.course_id, e.course_version_id, e.status, e.enrolled_at,
		       COALESCE(e.last_accessed_at, e.enrolled_at), cv.title, co.slug
		FROM enrollments e
		JOIN courses co ON co.id = e.course_id
		JOIN course_versions cv ON cv.id = e.course_version_id
		WHERE e.user_id=$1 AND e.course_id=$2 AND e.status IN ('ACTIVE','COMPLETED')`, userID, courseID).
		Scan(&e.ID, &e.UserID, &e.CourseID, &e.CourseVersionID, &e.Status, &e.EnrolledAt,
			&e.LastAccessedAt, &e.CourseTitle, &e.CourseSlug)
	if err == pgx.ErrNoRows {
		return e, ErrNotFound
	}
	return e, err
}

// HasActiveEntitlement is the authoritative access check for learning content.
func (r *Repository) HasActiveEntitlement(ctx context.Context, userID, courseID string) (bool, string, error) {
	var enrollmentID string
	err := r.DB.QueryRow(ctx, `
		SELECT e.id FROM enrollments e
		JOIN course_entitlements ce ON ce.enrollment_id = e.id
		WHERE e.user_id=$1 AND e.course_id=$2
		  AND e.status IN ('ACTIVE','COMPLETED')
		  AND ce.revoked_at IS NULL`, userID, courseID).Scan(&enrollmentID)
	if err == pgx.ErrNoRows {
		return false, "", nil
	}
	if err != nil {
		return false, "", err
	}
	return true, enrollmentID, nil
}

func (r *Repository) GetCourseOutline(ctx context.Context, userID, courseID string) (CourseOutline, error) {
	enr, err := r.GetEnrollmentForUser(ctx, userID, courseID)
	if err != nil {
		return CourseOutline{}, err
	}
	ok, _, err := r.HasActiveEntitlement(ctx, userID, courseID)
	if err != nil {
		return CourseOutline{}, err
	}
	if !ok {
		return CourseOutline{}, ErrForbidden
	}

	outline := CourseOutline{
		CourseID: enr.CourseID, CourseVersionID: enr.CourseVersionID,
		Title: enr.CourseTitle, Slug: enr.CourseSlug, Status: enr.Status,
		EnrollmentID: enr.ID, Completed: enr.Status == "COMPLETED",
	}

	modRows, err := r.DB.Query(ctx, `
		SELECT m.id, m.title, m.sort_order, m.is_required
		FROM course_modules m
		WHERE m.course_version_id = $1
		ORDER BY m.sort_order`, enr.CourseVersionID)
	if err != nil {
		return outline, err
	}
	defer modRows.Close()

	var modules []ModuleOutline
	for modRows.Next() {
		var m ModuleOutline
		if err = modRows.Scan(&m.ID, &m.Title, &m.SortOrder, &m.IsRequired); err != nil {
			return outline, err
		}
		modules = append(modules, m)
	}
	if err = modRows.Err(); err != nil {
		return outline, err
	}

	for i := range modules {
		lRows, err := r.DB.Query(ctx, `
			SELECT l.id, l.module_id, l.slug, lv.title, lv.lesson_type, l.sort_order,
			       m.sort_order, l.is_required, lv.estimated_duration_minutes,
			       COALESCE(lp.status, 'NOT_STARTED'), lp.completed_at
			FROM lessons l
			JOIN course_modules m ON m.id = l.module_id
			JOIN LATERAL (
			  SELECT * FROM lesson_versions WHERE lesson_id = l.id ORDER BY version_number DESC LIMIT 1
			) lv ON true
			LEFT JOIN lesson_progress lp ON lp.lesson_id = l.id AND lp.enrollment_id = $2
			WHERE l.module_id = $1
			ORDER BY l.sort_order`, modules[i].ID, enr.ID)
		if err != nil {
			return outline, err
		}
		for lRows.Next() {
			var ls LessonSummary
			if err = lRows.Scan(&ls.ID, &ls.ModuleID, &ls.Slug, &ls.Title, &ls.LessonType, &ls.SortOrder,
				&ls.ModuleSortOrder, &ls.IsRequired, &ls.EstimatedMinutes, &ls.ProgressStatus, &ls.CompletedAt); err != nil {
				lRows.Close()
				return outline, err
			}
			modules[i].Lessons = append(modules[i].Lessons, ls)
		}
		lRows.Close()
	}
	outline.Modules = modules

	var completed, total int
	_ = r.DB.QueryRow(ctx, `
		SELECT COUNT(*) FILTER (WHERE lp.status='COMPLETED'), COUNT(*)
		FROM lessons l
		JOIN course_modules m ON m.id = l.module_id
		LEFT JOIN lesson_progress lp ON lp.lesson_id = l.id AND lp.enrollment_id = $2
		WHERE m.course_version_id = $1`, enr.CourseVersionID, enr.ID).Scan(&completed, &total)
	if total > 0 {
		outline.ProgressPercent = float64(completed) * 100.0 / float64(total)
	}
	return outline, nil
}

func (r *Repository) GetLessonForLearner(ctx context.Context, userID, courseID, lessonID string) (LessonDetail, error) {
	ok, enrollmentID, err := r.HasActiveEntitlement(ctx, userID, courseID)
	if err != nil {
		return LessonDetail{}, err
	}
	if !ok {
		return LessonDetail{}, ErrForbidden
	}

	var d LessonDetail
	var content []byte
	err = r.DB.QueryRow(ctx, `
		SELECT l.id, l.module_id, lv.id, lv.title, COALESCE(lv.summary,''), lv.lesson_type,
		       lv.content, lv.estimated_duration_minutes, l.is_required,
		       COALESCE(lp.status, 'NOT_STARTED')
		FROM lessons l
		JOIN course_modules m ON m.id = l.module_id
		JOIN course_versions cv ON cv.id = m.course_version_id
		JOIN courses co ON co.id = cv.course_id
		JOIN enrollments e ON e.course_id = co.id AND e.id = $3
		JOIN LATERAL (
		  SELECT * FROM lesson_versions WHERE lesson_id = l.id ORDER BY version_number DESC LIMIT 1
		) lv ON true
		LEFT JOIN lesson_progress lp ON lp.lesson_id = l.id AND lp.enrollment_id = e.id
		WHERE l.id = $1 AND co.id = $2 AND co.current_published_version_id = cv.id`,
		lessonID, courseID, enrollmentID).
		Scan(&d.ID, &d.ModuleID, &d.VersionID, &d.Title, &d.Summary, &d.LessonType,
			&content, &d.EstimatedMinutes, &d.IsRequired, &d.ProgressStatus)
	if err == pgx.ErrNoRows {
		return d, ErrNotFound
	}
	if err != nil {
		return d, err
	}
	d.Content = content

	resRows, err := r.DB.Query(ctx, `
		SELECT id, resource_type, title, mime_type, size_bytes, external_url, asset_id::text
		FROM lesson_resources WHERE lesson_version_id = $1 ORDER BY created_at`, d.VersionID)
	if err != nil {
		return d, err
	}
	defer resRows.Close()
	for resRows.Next() {
		var res LessonResource
		var size *int64
		var url, asset *string
		if err = resRows.Scan(&res.ID, &res.Type, &res.Title, &res.MimeType, &size, &url, &asset); err != nil {
			return d, err
		}
		res.SizeBytes, res.ExternalURL, res.AssetID = size, url, asset
		d.Resources = append(d.Resources, res)
	}

	// previous / next within the same published version
	var prev, next *string
	_ = r.DB.QueryRow(ctx, `
		WITH ordered AS (
		  SELECT l.id, ROW_NUMBER() OVER (ORDER BY m.sort_order, l.sort_order) AS rn
		  FROM lessons l
		  JOIN course_modules m ON m.id = l.module_id
		  JOIN enrollments e ON e.course_version_id = m.course_version_id
		  WHERE e.id = $1
		)
		SELECT
		  (SELECT id FROM ordered WHERE rn = (SELECT rn-1 FROM ordered WHERE id=$2)),
		  (SELECT id FROM ordered WHERE rn = (SELECT rn+1 FROM ordered WHERE id=$2))
	`, enrollmentID, lessonID).Scan(&prev, &next)
	d.PrevLessonID, d.NextLessonID = prev, next

	_, _ = r.DB.Exec(ctx, `UPDATE enrollments SET last_accessed_at=now(), updated_at=now() WHERE id=$1`, enrollmentID)
	return d, nil
}

func (r *Repository) MarkLessonComplete(ctx context.Context, userID, courseID, lessonID string) error {
	ok, enrollmentID, err := r.HasActiveEntitlement(ctx, userID, courseID)
	if err != nil {
		return err
	}
	if !ok {
		return ErrForbidden
	}

	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var versionID string
	err = tx.QueryRow(ctx, `
		SELECT lv.id FROM lessons l
		JOIN course_modules m ON m.id = l.module_id
		JOIN enrollments e ON e.course_version_id = m.course_version_id AND e.id = $2
		JOIN LATERAL (SELECT id FROM lesson_versions WHERE lesson_id=l.id ORDER BY version_number DESC LIMIT 1) lv ON true
		WHERE l.id = $1`, lessonID, enrollmentID).Scan(&versionID)
	if err == pgx.ErrNoRows {
		return ErrNotFound
	}
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO lesson_progress(enrollment_id, lesson_id, lesson_version_id, status, started_at, completed_at, updated_at)
		VALUES($1,$2,$3,'COMPLETED',COALESCE((SELECT started_at FROM lesson_progress WHERE enrollment_id=$1 AND lesson_id=$2), now()), now(), now())
		ON CONFLICT (enrollment_id, lesson_id) DO UPDATE
		SET status='COMPLETED', completed_at=COALESCE(lesson_progress.completed_at, now()),
		    lesson_version_id=EXCLUDED.lesson_version_id, updated_at=now()`,
		enrollmentID, lessonID, versionID)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO learning_events(user_id, enrollment_id, event_type, source_id, metadata)
		VALUES($1,$2,'LESSON_COMPLETED',$3,'{}'::jsonb)
		ON CONFLICT (idempotency_key) DO NOTHING`, userID, enrollmentID, lessonID)
	// idempotency_key may be null; ignore unique violation noise
	_ = err

	return tx.Commit(ctx)
}

func (r *Repository) TryCompleteCourse(ctx context.Context, userID, courseID string) (bool, error) {
	ok, enrollmentID, err := r.HasActiveEntitlement(ctx, userID, courseID)
	if err != nil || !ok {
		return false, err
	}

	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)

	var versionID string
	var requiredLessons, completedRequired int
	err = tx.QueryRow(ctx, `
		SELECT e.course_version_id,
		  (SELECT COUNT(*) FROM lessons l JOIN course_modules m ON m.id=l.module_id
		   WHERE m.course_version_id=e.course_version_id AND l.is_required),
		  (SELECT COUNT(*) FROM lessons l JOIN course_modules m ON m.id=l.module_id
		   JOIN lesson_progress lp ON lp.lesson_id=l.id AND lp.enrollment_id=e.id AND lp.status='COMPLETED'
		   WHERE m.course_version_id=e.course_version_id AND l.is_required)
		FROM enrollments e WHERE e.id=$1 FOR UPDATE`, enrollmentID).
		Scan(&versionID, &requiredLessons, &completedRequired)
	if err != nil {
		return false, err
	}
	if requiredLessons == 0 || completedRequired < requiredLessons {
		return false, tx.Commit(ctx)
	}

	// required assessments that must be passed
	var requiredAssessments, passedAssessments int
	_ = tx.QueryRow(ctx, `
		SELECT
		  (SELECT COUNT(*) FROM assessments a WHERE a.course_version_id=$1 AND a.is_required),
		  (SELECT COUNT(DISTINCT a.id) FROM assessments a
		   JOIN assessment_versions av ON av.assessment_id=a.id
		   JOIN assessment_attempts aa ON aa.assessment_version_id=av.id AND aa.enrollment_id=$2
		   WHERE a.course_version_id=$1 AND a.is_required AND aa.passed IS TRUE)`, versionID, enrollmentID).
		Scan(&requiredAssessments, &passedAssessments)
	if requiredAssessments > 0 && passedAssessments < requiredAssessments {
		return false, tx.Commit(ctx)
	}

	var existing string
	err = tx.QueryRow(ctx, `SELECT id FROM course_completions WHERE user_id=$1 AND course_id=$2 AND policy_version=1`, userID, courseID).Scan(&existing)
	if err == nil {
		_, _ = tx.Exec(ctx, `UPDATE enrollments SET status='COMPLETED', updated_at=now() WHERE id=$1 AND status='ACTIVE'`, enrollmentID)
		return true, tx.Commit(ctx)
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO course_completions(user_id, course_id, enrollment_id, course_version_id, policy_version, completion_snapshot)
		VALUES($1,$2,$3,$4,1, jsonb_build_object('required_lessons', $5, 'completed_lessons', $6, 'required_assessments', $7, 'passed_assessments', $8))`,
		userID, courseID, enrollmentID, versionID, requiredLessons, completedRequired, requiredAssessments, passedAssessments)
	if err != nil {
		return false, err
	}
	_, err = tx.Exec(ctx, `UPDATE enrollments SET status='COMPLETED', updated_at=now() WHERE id=$1`, enrollmentID)
	if err != nil {
		return false, err
	}
	_, _ = tx.Exec(ctx, `
		INSERT INTO learning_events(user_id, enrollment_id, event_type, metadata)
		VALUES($1,$2,'COURSE_COMPLETED','{}'::jsonb)`, userID, enrollmentID)

	return true, tx.Commit(ctx)
}

func (r *Repository) Withdraw(ctx context.Context, userID, courseID string) error {
	tag, err := r.DB.Exec(ctx, `
		UPDATE enrollments SET status='DROPPED', updated_at=now()
		WHERE user_id=$1 AND course_id=$2 AND status='ACTIVE'`, userID, courseID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	_, _ = r.DB.Exec(ctx, `
		UPDATE course_entitlements SET revoked_at=now()
		WHERE user_id=$1 AND course_id=$2 AND revoked_at IS NULL`, userID, courseID)
	return nil
}

// ---------- Assessments ----------

type AssessmentSummary struct {
	ID, Code, Title     string
	IsRequired          bool
	PassingScorePercent float64
	MaxAttempts         *int
	TimeLimitSeconds    *int
	AttemptCount        int
	BestScorePercent    *float64
	Passed              bool
	VersionID           string
}

type QuestionView struct {
	ID, Type  string
	Prompt    json.RawMessage
	Points    float64
	SortOrder int
	Options   []OptionView
}

type OptionView struct {
	ID        string
	Body      json.RawMessage
	SortOrder int
}

type AttemptView struct {
	ID, Status            string
	AttemptNumber         int
	StartedAt             time.Time
	SubmittedAt, GradedAt *time.Time
	ScorePercent          *float64
	Passed                *bool
	Questions             []QuestionView
	// Answer keys / explanations only when disclosure allows
	ShowAnswers bool
	Results     []ResponseResult
}

type ResponseResult struct {
	QuestionID    string
	Response      json.RawMessage
	AwardedPoints *float64
	Correct       *bool
	Explanation   json.RawMessage
}

func (r *Repository) ListCourseAssessments(ctx context.Context, userID, courseID string) ([]AssessmentSummary, error) {
	ok, enrollmentID, err := r.HasActiveEntitlement(ctx, userID, courseID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrForbidden
	}
	rows, err := r.DB.Query(ctx, `
		SELECT a.id, a.code, a.is_required, av.id, av.title, av.passing_score_percent,
		       av.max_attempts, av.time_limit_seconds,
		       COALESCE((SELECT COUNT(*) FROM assessment_attempts aa
		                 WHERE aa.enrollment_id=$2 AND aa.assessment_version_id=av.id), 0),
		       (SELECT MAX(score_percent) FROM assessment_attempts aa
		        WHERE aa.enrollment_id=$2 AND aa.assessment_version_id=av.id AND aa.score_percent IS NOT NULL),
		       COALESCE((SELECT bool_or(passed) FROM assessment_attempts aa
		                 WHERE aa.enrollment_id=$2 AND aa.assessment_version_id=av.id AND aa.passed IS TRUE), false)
		FROM assessments a
		JOIN enrollments e ON e.id = $2
		JOIN LATERAL (
		  SELECT * FROM assessment_versions WHERE assessment_id = a.id ORDER BY version_number DESC LIMIT 1
		) av ON true
		WHERE a.course_version_id = e.course_version_id
		ORDER BY a.code`, courseID, enrollmentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AssessmentSummary
	for rows.Next() {
		var s AssessmentSummary
		if err = rows.Scan(&s.ID, &s.Code, &s.IsRequired, &s.VersionID, &s.Title, &s.PassingScorePercent,
			&s.MaxAttempts, &s.TimeLimitSeconds, &s.AttemptCount, &s.BestScorePercent, &s.Passed); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *Repository) StartAttempt(ctx context.Context, userID, courseID, assessmentID, idempotencyKey string) (AttemptView, error) {
	ok, enrollmentID, err := r.HasActiveEntitlement(ctx, userID, courseID)
	if err != nil {
		return AttemptView{}, err
	}
	if !ok {
		return AttemptView{}, ErrForbidden
	}

	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return AttemptView{}, err
	}
	defer tx.Rollback(ctx)

	if idempotencyKey != "" {
		var existing AttemptView
		err = tx.QueryRow(ctx, `
			SELECT id, status, attempt_number, started_at, submitted_at, graded_at, score_percent, passed
			FROM assessment_attempts WHERE user_id=$1 AND idempotency_key=$2`, userID, idempotencyKey).
			Scan(&existing.ID, &existing.Status, &existing.AttemptNumber, &existing.StartedAt,
				&existing.SubmittedAt, &existing.GradedAt, &existing.ScorePercent, &existing.Passed)
		if err == nil {
			_ = tx.Commit(ctx)
			qs, _ := r.loadQuestions(ctx, tx, existing.ID, false)
			existing.Questions = qs
			return existing, nil
		}
		if err != pgx.ErrNoRows {
			return AttemptView{}, err
		}
	}

	var versionID string
	var maxAttempts *int
	err = tx.QueryRow(ctx, `
		SELECT av.id, av.max_attempts
		FROM assessments a
		JOIN enrollments e ON e.id = $3 AND e.course_version_id = a.course_version_id
		JOIN LATERAL (
		  SELECT * FROM assessment_versions WHERE assessment_id = a.id ORDER BY version_number DESC LIMIT 1
		) av ON true
		WHERE a.id = $1 AND e.user_id = $2`, assessmentID, userID, enrollmentID).Scan(&versionID, &maxAttempts)
	if err == pgx.ErrNoRows {
		return AttemptView{}, ErrNotFound
	}
	if err != nil {
		return AttemptView{}, err
	}

	var priorCount int
	_ = tx.QueryRow(ctx, `
		SELECT COUNT(*) FROM assessment_attempts
		WHERE enrollment_id=$1 AND assessment_version_id=$2`, enrollmentID, versionID).Scan(&priorCount)
	if maxAttempts != nil && priorCount >= *maxAttempts {
		return AttemptView{}, ErrNotEligible
	}

	var attempt AttemptView
	attempt.AttemptNumber = priorCount + 1
	err = tx.QueryRow(ctx, `
		INSERT INTO assessment_attempts(user_id, assessment_version_id, enrollment_id, status, attempt_number, idempotency_key)
		VALUES($1,$2,$3,'IN_PROGRESS',$4,NULLIF($5,''))
		RETURNING id, status, attempt_number, started_at`,
		userID, versionID, enrollmentID, attempt.AttemptNumber, idempotencyKey).
		Scan(&attempt.ID, &attempt.Status, &attempt.AttemptNumber, &attempt.StartedAt)
	if err != nil {
		return AttemptView{}, err
	}
	if err = tx.Commit(ctx); err != nil {
		return AttemptView{}, err
	}
	qs, err := r.loadQuestions(ctx, r.DB, attempt.ID, false)
	if err != nil {
		return attempt, err
	}
	attempt.Questions = qs
	return attempt, nil
}

type dbQuerier interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

func (r *Repository) loadQuestions(ctx context.Context, db dbQuerier, attemptID string, includeKeys bool) ([]QuestionView, error) {
	var versionID string
	err := db.QueryRow(ctx, `SELECT assessment_version_id FROM assessment_attempts WHERE id=$1`, attemptID).Scan(&versionID)
	if err != nil {
		return nil, err
	}
	qRows, err := db.Query(ctx, `
		SELECT id, question_type, prompt, points, sort_order
		FROM assessment_questions WHERE assessment_version_id=$1 ORDER BY sort_order`, versionID)
	if err != nil {
		return nil, err
	}
	defer qRows.Close()
	var questions []QuestionView
	for qRows.Next() {
		var q QuestionView
		if err = qRows.Scan(&q.ID, &q.Type, &q.Prompt, &q.Points, &q.SortOrder); err != nil {
			return nil, err
		}
		questions = append(questions, q)
	}
	if err = qRows.Err(); err != nil {
		return nil, err
	}
	for i := range questions {
		oRows, err := db.Query(ctx, `
			SELECT id, option_body, sort_order FROM assessment_options
			WHERE question_id=$1 ORDER BY sort_order`, questions[i].ID)
		if err != nil {
			return nil, err
		}
		for oRows.Next() {
			var o OptionView
			if err = oRows.Scan(&o.ID, &o.Body, &o.SortOrder); err != nil {
				oRows.Close()
				return nil, err
			}
			questions[i].Options = append(questions[i].Options, o)
		}
		oRows.Close()
	}
	return questions, nil
}

// SubmitAttempt grades auto-gradable questions (SINGLE_CHOICE, MULTI_SELECT, TRUE_FALSE).
// SHORT_ANSWER is left for manual grading (awarded_points NULL).
func (r *Repository) SubmitAttempt(ctx context.Context, userID, attemptID string, answers map[string]json.RawMessage) (AttemptView, error) {
	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return AttemptView{}, err
	}
	defer tx.Rollback(ctx)

	var enrollmentID, versionID, status, ownerID string
	var startedAt time.Time
	var timeLimit *int
	var passMark float64
	var disclosure string
	err = tx.QueryRow(ctx, `
		SELECT aa.enrollment_id, aa.assessment_version_id, aa.status, aa.started_at,
		       av.time_limit_seconds, av.passing_score_percent, av.answer_disclosure, e.user_id
		FROM assessment_attempts aa
		JOIN assessment_versions av ON av.id = aa.assessment_version_id
		JOIN enrollments e ON e.id = aa.enrollment_id
		WHERE aa.id = $1`, attemptID).
		Scan(&enrollmentID, &versionID, &status, &startedAt, &timeLimit, &passMark, &disclosure, &ownerID)
	if err == pgx.ErrNoRows {
		return AttemptView{}, ErrNotFound
	}
	if err != nil {
		return AttemptView{}, err
	}
	if ownerID != userID {
		return AttemptView{}, ErrForbidden
	}
	if status != "IN_PROGRESS" {
		return AttemptView{}, ErrConflict
	}
	if timeLimit != nil && time.Since(startedAt) > time.Duration(*timeLimit)*time.Second {
		_, _ = tx.Exec(ctx, `UPDATE assessment_attempts SET status='EXPIRED' WHERE id=$1`, attemptID)
		_ = tx.Commit(ctx)
		return AttemptView{}, ErrNotEligible
	}

	qRows, err := tx.Query(ctx, `
		SELECT q.id, q.question_type, q.points, COALESCE(ak.answer_key, 'null'::jsonb), COALESCE(ak.explanation, 'null'::jsonb)
		FROM assessment_questions q
		LEFT JOIN assessment_answer_keys ak ON ak.question_id = q.id
		WHERE q.assessment_version_id = $1`, versionID)
	if err != nil {
		return AttemptView{}, err
	}
	type qMeta struct {
		ID, Type         string
		Points           float64
		Key, Explanation json.RawMessage
	}
	var metas []qMeta
	for qRows.Next() {
		var m qMeta
		if err = qRows.Scan(&m.ID, &m.Type, &m.Points, &m.Key, &m.Explanation); err != nil {
			qRows.Close()
			return AttemptView{}, err
		}
		metas = append(metas, m)
	}
	qRows.Close()

	var totalPoints, awarded float64
	var needsManual bool
	results := make([]ResponseResult, 0, len(metas))
	for _, m := range metas {
		totalPoints += m.Points
		resp, has := answers[m.ID]
		if !has {
			resp = json.RawMessage("null")
		}
		var pts *float64
		var correct *bool
		switch m.Type {
		case "SINGLE_CHOICE", "TRUE_FALSE":
			c := jsonEqual(resp, m.Key)
			correct = &c
			v := 0.0
			if c {
				v = m.Points
			}
			pts = &v
			awarded += v
		case "MULTI_SELECT":
			c := jsonSetEqual(resp, m.Key)
			correct = &c
			v := 0.0
			if c {
				v = m.Points
			}
			pts = &v
			awarded += v
		default: // SHORT_ANSWER — manual
			needsManual = true
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO assessment_responses(attempt_id, question_id, response, awarded_points, feedback)
			VALUES($1,$2,$3,$4,$5)
			ON CONFLICT (attempt_id, question_id) DO UPDATE
			SET response=EXCLUDED.response, awarded_points=EXCLUDED.awarded_points, feedback=EXCLUDED.feedback`,
			attemptID, m.ID, resp, pts, m.Explanation)
		if err != nil {
			return AttemptView{}, err
		}
		rr := ResponseResult{QuestionID: m.ID, Response: resp, AwardedPoints: pts, Correct: correct}
		if disclosure == "AFTER_SUBMISSION" || (disclosure == "AFTER_PASS" && correct != nil && *correct) {
			rr.Explanation = m.Explanation
		}
		results = append(results, rr)
	}

	score := 0.0
	if totalPoints > 0 {
		score = (awarded / totalPoints) * 100
	}
	passed := score >= passMark && !needsManual
	statusOut := "GRADED"
	if needsManual {
		statusOut = "SUBMITTED"
		passed = false
	}
	_, err = tx.Exec(ctx, `
		UPDATE assessment_attempts
		SET status=$2, submitted_at=now(), graded_at=CASE WHEN $2='GRADED' THEN now() ELSE NULL END,
		    score_percent=$3, passed=$4
		WHERE id=$1`, attemptID, statusOut, score, passed)
	if err != nil {
		return AttemptView{}, err
	}
	if err = tx.Commit(ctx); err != nil {
		return AttemptView{}, err
	}

	show := disclosure == "AFTER_SUBMISSION" || (disclosure == "AFTER_PASS" && passed)
	return AttemptView{
		ID: attemptID, Status: statusOut, ScorePercent: &score, Passed: &passed,
		ShowAnswers: show, Results: results,
	}, nil
}

func jsonEqual(a, b json.RawMessage) bool {
	var x, y any
	if json.Unmarshal(a, &x) != nil || json.Unmarshal(b, &y) != nil {
		return false
	}
	ax, _ := json.Marshal(x)
	ay, _ := json.Marshal(y)
	return string(ax) == string(ay)
}

func jsonSetEqual(a, b json.RawMessage) bool {
	var xa, xb []any
	if json.Unmarshal(a, &xa) != nil || json.Unmarshal(b, &xb) != nil {
		return false
	}
	if len(xa) != len(xb) {
		return false
	}
	set := map[string]int{}
	for _, v := range xa {
		bs, _ := json.Marshal(v)
		set[string(bs)]++
	}
	for _, v := range xb {
		bs, _ := json.Marshal(v)
		set[string(bs)]--
		if set[string(bs)] < 0 {
			return false
		}
	}
	return true
}
