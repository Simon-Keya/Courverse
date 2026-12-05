package catalog

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPublishedCourseSnapshotRejectsMutation(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not configured")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)

	var userID, categoryID, courseID, versionID, moduleID, lessonID string
	unique := time.Now().UTC().Format("20060102150405000000000")
	if err = tx.QueryRow(ctx, `INSERT INTO users(email,username,password_hash,email_verified_at) VALUES($1,$2,'test-hash',now()) RETURNING id`, "catalog-"+unique+"@example.test", "catalog-"+unique).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	if err = tx.QueryRow(ctx, `INSERT INTO categories(name,slug) VALUES('Integration category','integration-`+unique+`') RETURNING id`).Scan(&categoryID); err != nil {
		t.Fatal(err)
	}
	if err = tx.QueryRow(ctx, `INSERT INTO courses(slug,created_by) VALUES($1,$2) RETURNING id`, "integration-course-"+unique, userID).Scan(&courseID); err != nil {
		t.Fatal(err)
	}
	if err = tx.QueryRow(ctx, `INSERT INTO course_versions(course_id,version_number,title,description,created_by) VALUES($1,1,'Integration course','A sufficiently detailed course description for the immutability integration test.', $2) RETURNING id`, courseID, userID).Scan(&versionID); err != nil {
		t.Fatal(err)
	}
	if _, err = tx.Exec(ctx, `INSERT INTO course_version_categories(course_version_id,category_id) VALUES($1,$2)`, versionID, categoryID); err != nil {
		t.Fatal(err)
	}
	if err = tx.QueryRow(ctx, `INSERT INTO course_modules(course_version_id,title,sort_order) VALUES($1,'Module one',0) RETURNING id`, versionID).Scan(&moduleID); err != nil {
		t.Fatal(err)
	}
	if err = tx.QueryRow(ctx, `INSERT INTO lessons(module_id,slug,sort_order) VALUES($1,'lesson-one',0) RETURNING id`, moduleID).Scan(&lessonID); err != nil {
		t.Fatal(err)
	}
	if _, err = tx.Exec(ctx, `INSERT INTO lesson_versions(lesson_id,version_number,title,lesson_type,content) VALUES($1,1,'Lesson one','READING','{"schemaVersion":1,"blocks":[]}'::jsonb)`, lessonID); err != nil {
		t.Fatal(err)
	}
	if _, err = tx.Exec(ctx, `UPDATE course_versions SET published_at=now(),published_by=$2 WHERE id=$1`, versionID, userID); err != nil {
		t.Fatal(err)
	}
	if _, err = tx.Exec(ctx, `UPDATE courses SET status='PUBLISHED',current_published_version_id=$2 WHERE id=$1`, courseID, versionID); err != nil {
		t.Fatal(err)
	}

	if _, err = tx.Exec(ctx, `SAVEPOINT before_module_update`); err != nil {
		t.Fatal(err)
	}
	_, err = tx.Exec(ctx, `UPDATE course_modules SET title='Tampered' WHERE id=$1`, moduleID)
	assertImmutableError(t, err)
	if _, err = tx.Exec(ctx, `ROLLBACK TO SAVEPOINT before_module_update`); err != nil {
		t.Fatal(err)
	}

	if _, err = tx.Exec(ctx, `SAVEPOINT before_lesson_insert`); err != nil {
		t.Fatal(err)
	}
	_, err = tx.Exec(ctx, `INSERT INTO lessons(module_id,slug,sort_order) VALUES($1,'injected-lesson',1)`, moduleID)
	assertImmutableError(t, err)
	if _, err = tx.Exec(ctx, `ROLLBACK TO SAVEPOINT before_lesson_insert`); err != nil {
		t.Fatal(err)
	}

	if _, err = tx.Exec(ctx, `SAVEPOINT before_version_update`); err != nil {
		t.Fatal(err)
	}
	_, err = tx.Exec(ctx, `UPDATE course_versions SET title='Tampered' WHERE id=$1`, versionID)
	assertImmutableError(t, err)
	if _, err = tx.Exec(ctx, `ROLLBACK TO SAVEPOINT before_version_update`); err != nil {
		t.Fatal(err)
	}
}

func assertImmutableError(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("expected published snapshot mutation to be rejected")
	}
	var pgErr *pgconn.PgError
	if !asPGError(err, &pgErr) || pgErr.Code != "55000" {
		t.Fatalf("expected SQLSTATE 55000, got %v", err)
	}
}

func asPGError(err error, target **pgconn.PgError) bool { return errors.As(err, target) }
