package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/courverse/courverse-api/internal/httpapi"
	"github.com/courverse/courverse-api/internal/identity"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
var uuidPattern = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[1-8][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

type CatalogHandler struct {
	DB       *pgxpool.Pool
	Identity *identity.Repository
}

type categoryInput struct {
	Name        string  `json:"name"`
	Slug        string  `json:"slug"`
	Description string  `json:"description"`
	ParentID    *string `json:"parentId"`
	SortOrder   int     `json:"sortOrder"`
	IsActive    *bool   `json:"isActive"`
}
type courseInput struct {
	Title                    string    `json:"title"`
	Slug                     string    `json:"slug"`
	ShortDescription         string    `json:"shortDescription"`
	Description              string    `json:"description"`
	Difficulty               string    `json:"difficulty"`
	ThumbnailStorageKey      string    `json:"thumbnailStorageKey"`
	EstimatedDurationMinutes int       `json:"estimatedDurationMinutes"`
	LearningOutcomes         []string  `json:"learningOutcomes"`
	Prerequisites            []string  `json:"prerequisites"`
	CategoryIDs              *[]string `json:"categoryIds"`
	CertificateMode          string    `json:"certificateMode"`
	CertificatePriceMinor    int64     `json:"certificatePriceMinor"`
	CertificateCurrency      string    `json:"certificateCurrency"`
}
type moduleInput struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	SortOrder   int    `json:"sortOrder"`
	IsRequired  bool   `json:"isRequired"`
}
type lessonInput struct {
	Slug            string         `json:"slug"`
	Title           string         `json:"title"`
	Summary         string         `json:"summary"`
	Type            string         `json:"type"`
	DurationMinutes int            `json:"durationMinutes"`
	SortOrder       int            `json:"sortOrder"`
	IsRequired      bool           `json:"isRequired"`
	Content         map[string]any `json:"content"`
}
type staffInput struct {
	UserID string `json:"userId"`
	Role   string `json:"role"`
}
type reviewInput struct {
	Message string `json:"message"`
}

func (h *CatalogHandler) Categories(c *gin.Context) {
	rows, err := h.DB.Query(c.Request.Context(), `SELECT c.id,c.parent_id,c.name,c.slug,COALESCE(c.description,''),c.sort_order,c.is_active,
	(SELECT count(DISTINCT cvc.course_version_id) FROM course_version_categories cvc JOIN course_versions cv ON cv.id=cvc.course_version_id JOIN courses co ON co.current_published_version_id=cv.id WHERE cvc.category_id=c.id AND co.status<>'ARCHIVED')
	FROM categories c WHERE c.is_active=true ORDER BY c.sort_order,c.name`)
	if err != nil {
		apiError(c, 500, "CATALOG_UNAVAILABLE", "Could not load categories")
		return
	}
	defer rows.Close()
	out := make([]gin.H, 0)
	for rows.Next() {
		var id, name, slug, desc string
		var parent *string
		var sort int
		var active bool
		var count int
		if err = rows.Scan(&id, &parent, &name, &slug, &desc, &sort, &active, &count); err != nil {
			apiError(c, 500, "CATALOG_UNAVAILABLE", "Could not load categories")
			return
		}
		out = append(out, gin.H{"id": id, "parentId": parent, "name": name, "slug": slug, "description": desc, "sortOrder": sort, "isActive": active, "courseCount": count})
	}
	if rows.Err() != nil {
		apiError(c, 500, "CATALOG_UNAVAILABLE", "Could not load categories")
		return
	}
	c.JSON(200, out)
}

func (h *CatalogHandler) CategoryBySlug(c *gin.Context) {
	var id, name, slug, description string
	var sortOrder int
	var count int
	err := h.DB.QueryRow(c.Request.Context(), `SELECT ca.id,ca.name,ca.slug,COALESCE(ca.description,''),ca.sort_order,(SELECT count(DISTINCT cvc.course_version_id) FROM course_version_categories cvc JOIN courses co ON co.current_published_version_id=cvc.course_version_id WHERE cvc.category_id=ca.id AND co.status<>'ARCHIVED') FROM categories ca WHERE ca.slug=$1 AND ca.is_active`, c.Param("slug")).Scan(&id, &name, &slug, &description, &sortOrder, &count)
	if err == pgx.ErrNoRows {
		apiError(c, 404, "CATEGORY_NOT_FOUND", "Category not found")
		return
	}
	if err != nil {
		apiError(c, 500, "CATALOG_UNAVAILABLE", "Could not load category")
		return
	}
	c.JSON(200, gin.H{"id": id, "name": name, "slug": slug, "description": description, "sortOrder": sortOrder, "orderIndex": sortOrder, "courseCount": count})
}

func (h *CatalogHandler) CreateCategory(c *gin.Context) {
	var in categoryInput
	if c.ShouldBindJSON(&in) != nil || !validName(in.Name) {
		apiError(c, 400, "INVALID_CATEGORY", "A valid category name is required")
		return
	}
	if in.ParentID != nil && *in.ParentID == "" {
		in.ParentID = nil
	}
	if in.ParentID != nil && !uuidPattern.MatchString(*in.ParentID) {
		apiError(c, 400, "INVALID_PARENT", "Parent category ID must be a UUID")
		return
	}
	in.Slug = strings.ToLower(strings.TrimSpace(in.Slug))
	if in.Slug == "" {
		in.Slug = slugify(in.Name)
	}
	if !slugPattern.MatchString(in.Slug) {
		apiError(c, 400, "INVALID_SLUG", "Category slug is invalid")
		return
	}
	var id string
	err := h.DB.QueryRow(c.Request.Context(), `INSERT INTO categories(parent_id,name,slug,description,sort_order) VALUES($1,$2,$3,NULLIF($4,''),$5) RETURNING id`, in.ParentID, strings.TrimSpace(in.Name), in.Slug, strings.TrimSpace(in.Description), in.SortOrder).Scan(&id)
	if err != nil {
		writeDBError(c, err, "CATEGORY_CREATE_FAILED")
		return
	}
	h.audit(c, "catalog.category.created", "category", id, "Category created")
	c.JSON(201, gin.H{"id": id, "name": strings.TrimSpace(in.Name), "slug": in.Slug})
}

func (h *CatalogHandler) UpdateCategory(c *gin.Context) {
	var in categoryInput
	if c.ShouldBindJSON(&in) != nil || !validName(in.Name) {
		apiError(c, 400, "INVALID_CATEGORY", "A valid category name is required")
		return
	}
	if in.ParentID != nil && *in.ParentID == "" {
		in.ParentID = nil
	}
	if in.ParentID != nil && !uuidPattern.MatchString(*in.ParentID) {
		apiError(c, 400, "INVALID_PARENT", "Parent category ID must be a UUID")
		return
	}
	in.Slug = strings.ToLower(strings.TrimSpace(in.Slug))
	if in.Slug == "" {
		in.Slug = slugify(in.Name)
	}
	if !slugPattern.MatchString(in.Slug) {
		apiError(c, 400, "INVALID_SLUG", "Category slug is invalid")
		return
	}
	tag, err := h.DB.Exec(c.Request.Context(), `UPDATE categories SET parent_id=$2,name=$3,slug=$4,description=NULLIF($5,''),sort_order=$6,is_active=COALESCE($7,is_active),updated_at=now() WHERE id=$1`, c.Param("categoryID"), in.ParentID, strings.TrimSpace(in.Name), in.Slug, strings.TrimSpace(in.Description), in.SortOrder, in.IsActive)
	if err != nil {
		writeDBError(c, err, "CATEGORY_UPDATE_FAILED")
		return
	}
	if tag.RowsAffected() == 0 {
		apiError(c, 404, "NOT_FOUND", "Category not found")
		return
	}
	h.audit(c, "catalog.category.updated", "category", c.Param("categoryID"), "Category updated")
	c.JSON(200, gin.H{"updated": true})
}

func (h *CatalogHandler) ListCourses(c *gin.Context) {
	page := intQuery(c, "page", 1)
	limit := intQuery(c, "limit", 12)
	if page < 1 {
		page = 1
	}
	if page > 1000000 {
		page = 1000000
	}
	if limit < 1 {
		limit = 12
	}
	if limit > 50 {
		limit = 50
	}
	offset := (page - 1) * limit
	search := strings.TrimSpace(c.Query("search"))
	difficulty := strings.ToUpper(strings.TrimSpace(c.Query("difficulty")))
	category := strings.TrimSpace(c.Query("categoryId"))
	if len(search) > 120 {
		apiError(c, 400, "INVALID_SEARCH", "Search query is too long")
		return
	}
	if category != "" && !uuidPattern.MatchString(category) {
		apiError(c, 400, "INVALID_CATEGORY", "Category filter must be a UUID")
		return
	}
	args := []any{"%" + search + "%", difficulty, category, limit, offset}
	rows, err := h.DB.Query(c.Request.Context(), `SELECT co.id,co.slug,cv.title,COALESCE(cv.short_description,''),cv.description,cv.difficulty,COALESCE(cv.thumbnail_storage_key,''),cv.estimated_duration_minutes,cv.learning_outcomes,cv.prerequisites,cv.certificate_mode,cv.certificate_price_minor,cv.certificate_currency,cv.created_at,cv.published_at,
	(SELECT count(*) FROM course_modules cm WHERE cm.course_version_id=cv.id),
	(SELECT count(*) FROM lessons l JOIN course_modules cm ON cm.id=l.module_id WHERE cm.course_version_id=cv.id),
	COALESCE((SELECT string_agg(cat.name,', ' ORDER BY cat.sort_order,cat.name) FROM course_version_categories cc JOIN categories cat ON cat.id=cc.category_id WHERE cc.course_version_id=cv.id AND cat.is_active),'')
	FROM courses co JOIN course_versions cv ON cv.id=co.current_published_version_id
	WHERE co.current_published_version_id IS NOT NULL AND co.status<>'ARCHIVED' AND ($1='%%' OR cv.title ILIKE $1 OR cv.description ILIKE $1 OR cv.short_description ILIKE $1)
	AND ($2='' OR cv.difficulty=$2) AND ($3='' OR EXISTS(SELECT 1 FROM course_version_categories cc WHERE cc.course_version_id=cv.id AND cc.category_id=NULLIF($3,'')::uuid))
	ORDER BY cv.published_at DESC NULLS LAST, cv.created_at DESC LIMIT $4 OFFSET $5`, args...)
	if err != nil {
		apiError(c, 500, "CATALOG_UNAVAILABLE", "Could not load courses")
		return
	}
	defer rows.Close()
	data := make([]gin.H, 0)
	for rows.Next() {
		var id, slug, title, short, desc, diff, thumb, currency, cats string
		var mins, modules, lessons int
		var outcomes, prereq []byte
		var cert string
		var price int64
		var created, published time.Time
		if err = rows.Scan(&id, &slug, &title, &short, &desc, &diff, &thumb, &mins, &outcomes, &prereq, &cert, &price, &currency, &created, &published, &modules, &lessons, &cats); err != nil {
			apiError(c, 500, "CATALOG_UNAVAILABLE", "Could not load courses")
			return
		}
		data = append(data, gin.H{"id": id, "slug": slug, "title": title, "shortDescription": short, "description": desc, "difficulty": strings.ToLower(diff), "thumbnailUrl": "", "durationMinutes": mins, "moduleCount": modules, "lessonCount": lessons, "lessonsCount": lessons, "learningOutcomes": rawJSON(outcomes), "requirements": rawJSON(prereq), "certificateMode": cert, "certificatePriceMinor": price, "certificateCurrency": strings.TrimSpace(currency), "isFree": true, "price": 0, "categoryNames": cats, "createdAt": created, "publishedAt": published})
	}
	if rows.Err() != nil {
		apiError(c, 500, "CATALOG_UNAVAILABLE", "Could not load courses")
		return
	}
	var total int
	err = h.DB.QueryRow(c.Request.Context(), `SELECT count(*) FROM courses co JOIN course_versions cv ON cv.id=co.current_published_version_id WHERE co.current_published_version_id IS NOT NULL AND co.status<>'ARCHIVED' AND ($1='%%' OR cv.title ILIKE $1 OR cv.description ILIKE $1 OR cv.short_description ILIKE $1) AND ($2='' OR cv.difficulty=$2) AND ($3='' OR EXISTS(SELECT 1 FROM course_version_categories cc WHERE cc.course_version_id=cv.id AND cc.category_id=NULLIF($3,'')::uuid))`, args[0], difficulty, category).Scan(&total)
	if err != nil {
		apiError(c, 500, "CATALOG_UNAVAILABLE", "Could not count courses")
		return
	}
	c.JSON(200, gin.H{"data": data, "meta": gin.H{"total": total, "page": page, "limit": limit, "totalPages": (total + limit - 1) / limit}})
}

func (h *CatalogHandler) PublicCourse(c *gin.Context) {
	key := c.Param("courseKey")
	var id, slug, title, short, desc, diff, thumb, cert, currency string
	var mins int
	var published time.Time
	var price int64
	var outcomes, prereq []byte
	var version string
	err := h.DB.QueryRow(c.Request.Context(), `SELECT co.id,co.slug,cv.id,cv.title,COALESCE(cv.short_description,''),cv.description,cv.difficulty,COALESCE(cv.thumbnail_storage_key,''),cv.estimated_duration_minutes,cv.learning_outcomes,cv.prerequisites,cv.certificate_mode,cv.certificate_price_minor,cv.certificate_currency,cv.published_at FROM courses co JOIN course_versions cv ON cv.id=co.current_published_version_id WHERE co.current_published_version_id IS NOT NULL AND co.status<>'ARCHIVED' AND (co.slug=$1 OR co.id::text=$1)`, key).Scan(&id, &slug, &version, &title, &short, &desc, &diff, &thumb, &mins, &outcomes, &prereq, &cert, &price, &currency, &published)
	if err == pgx.ErrNoRows {
		apiError(c, 404, "COURSE_NOT_FOUND", "Course not found")
		return
	}
	if err != nil {
		apiError(c, 500, "CATALOG_UNAVAILABLE", "Could not load course")
		return
	}
	mods, err := h.modulesForVersion(c.Request.Context(), version, false)
	if err != nil {
		apiError(c, 500, "CATALOG_UNAVAILABLE", "Could not load course curriculum")
		return
	}
	cats := make([]gin.H, 0)
	cr, err := h.DB.Query(c.Request.Context(), `SELECT ca.id,ca.name,ca.slug FROM course_version_categories cc JOIN categories ca ON ca.id=cc.category_id WHERE cc.course_version_id=$1 AND ca.is_active ORDER BY ca.sort_order,ca.name`, version)
	if err != nil {
		apiError(c, 500, "CATALOG_UNAVAILABLE", "Could not load categories")
		return
	}
	defer cr.Close()
	for cr.Next() {
		var ci, cn, cs string
		if cr.Scan(&ci, &cn, &cs) == nil {
			cats = append(cats, gin.H{"id": ci, "name": cn, "slug": cs})
		}
	}
	var primaryCategory any
	if len(cats) > 0 {
		primaryCategory = cats[0]
	}
	c.JSON(200, gin.H{"id": id, "slug": slug, "versionId": version, "title": title, "shortDescription": short, "description": desc, "difficulty": strings.ToLower(diff), "thumbnailUrl": "", "durationMinutes": mins, "learningOutcomes": rawJSON(outcomes), "requirements": rawJSON(prereq), "certificateMode": cert, "certificatePriceMinor": price, "certificateCurrency": strings.TrimSpace(currency), "isFree": true, "price": 0, "categories": cats, "category": primaryCategory, "publishedAt": published, "sections": mods})
}

func (h *CatalogHandler) CreateCourse(c *gin.Context) {
	var in courseInput
	if c.ShouldBindJSON(&in) != nil || !validName(in.Title) || len(strings.TrimSpace(in.Description)) < 20 {
		apiError(c, 400, "INVALID_COURSE", "Title and a meaningful course description are required")
		return
	}
	if !validCourseInput(&in) || strings.TrimSpace(in.ThumbnailStorageKey) != "" {
		apiError(c, 400, "INVALID_COURSE", "Course settings are invalid; storage keys must come from the verified asset upload workflow")
		return
	}
	in.Slug = strings.ToLower(strings.TrimSpace(in.Slug))
	if in.Slug == "" {
		in.Slug = slugify(in.Title)
	}
	if !slugPattern.MatchString(in.Slug) {
		apiError(c, 400, "INVALID_SLUG", "Course slug is invalid")
		return
	}
	p, _ := httpapi.PrincipalFrom(c)
	tx, err := h.DB.Begin(c.Request.Context())
	if err != nil {
		apiError(c, 500, "COURSE_CREATE_FAILED", "Could not create course")
		return
	}
	defer tx.Rollback(c.Request.Context())
	var id, version string
	err = tx.QueryRow(c.Request.Context(), `INSERT INTO courses(slug,status,access_mode,certificate_mode,certificate_price_minor,certificate_currency,created_by) VALUES($1,'DRAFT','FREE',$2,$3,$4,$5) RETURNING id`, in.Slug, in.CertificateMode, in.CertificatePriceMinor, in.CertificateCurrency, p.UserID).Scan(&id)
	if err == nil {
		err = tx.QueryRow(c.Request.Context(), `INSERT INTO course_versions(course_id,version_number,title,short_description,description,difficulty,thumbnail_storage_key,estimated_duration_minutes,learning_outcomes,prerequisites,certificate_mode,certificate_price_minor,certificate_currency,created_by) VALUES($1,1,$2,NULLIF($3,''),$4,$5,NULLIF($6,''),$7,$8::jsonb,$9::jsonb,$10,$11,$12,$13) RETURNING id`, id, strings.TrimSpace(in.Title), strings.TrimSpace(in.ShortDescription), strings.TrimSpace(in.Description), strings.ToUpper(in.Difficulty), strings.TrimSpace(in.ThumbnailStorageKey), in.EstimatedDurationMinutes, jsonBytes(in.LearningOutcomes), jsonBytes(in.Prerequisites), in.CertificateMode, in.CertificatePriceMinor, in.CertificateCurrency, p.UserID).Scan(&version)
	}
	if err == nil {
		_, err = tx.Exec(c.Request.Context(), `INSERT INTO course_staff(course_id,user_id,assignment_role,assigned_by) VALUES($1,$2,'AUTHOR',$2) ON CONFLICT DO NOTHING`, id, p.UserID)
	}
	if err == nil && in.CategoryIDs != nil {
		err = replaceCategories(c.Request.Context(), tx, version, *in.CategoryIDs)
	}
	if err == nil {
		_, err = tx.Exec(c.Request.Context(), `INSERT INTO audit_logs(actor_user_id,action,resource_type,resource_id,reason) VALUES($1,'catalog.course.created','course',$2,'Course draft created')`, p.UserID, id)
	}
	if err != nil {
		if errors.Is(err, errInvalidCategory) {
			apiError(c, 400, "INVALID_CATEGORY", "One or more selected categories are missing or inactive")
			return
		}
		writeDBError(c, err, "COURSE_CREATE_FAILED")
		return
	}
	if err = tx.Commit(c.Request.Context()); err != nil {
		apiError(c, 500, "COURSE_CREATE_FAILED", "Could not create course")
		return
	}
	c.JSON(201, gin.H{"id": id, "slug": in.Slug, "versionId": version, "status": "DRAFT"})
}

func (h *CatalogHandler) StaffCourses(c *gin.Context) {
	p, _ := httpapi.PrincipalFrom(c)
	rows, err := h.DB.Query(c.Request.Context(), `SELECT co.id,co.slug,co.status,cv.id,cv.version_number,cv.title,cv.created_at FROM courses co JOIN LATERAL(SELECT * FROM course_versions WHERE course_id=co.id ORDER BY version_number DESC LIMIT 1) cv ON true WHERE EXISTS(SELECT 1 FROM course_staff cs WHERE cs.course_id=co.id AND cs.user_id=$1) OR EXISTS(SELECT 1 FROM user_roles ur JOIN roles r ON r.id=ur.role_id WHERE ur.user_id=$1 AND r.code IN ('ADMIN','SUPER_ADMIN')) ORDER BY cv.created_at DESC`, p.UserID)
	if err != nil {
		apiError(c, 500, "COURSES_UNAVAILABLE", "Could not load assigned courses")
		return
	}
	defer rows.Close()
	out := make([]gin.H, 0)
	for rows.Next() {
		var id, slug, status, vid, title string
		var n int
		var updated time.Time
		if rows.Scan(&id, &slug, &status, &vid, &n, &title, &updated) == nil {
			out = append(out, gin.H{"id": id, "slug": slug, "status": status, "versionId": vid, "version": n, "title": title, "updatedAt": updated})
		}
	}
	c.JSON(200, out)
}

func (h *CatalogHandler) CourseDetail(c *gin.Context) {
	id := c.Param("courseID")
	if !h.canAccessCourse(c.Request.Context(), c, id, "courses.edit_assigned", "AUTHOR") && !h.canReviewCourse(c.Request.Context(), mustUserID(c), id) {
		apiError(c, 403, "FORBIDDEN", "You are not assigned to this course")
		return
	}
	var slug, status, version, title, short, desc, diff, thumb, cert, currency string
	var n, mins int
	var price int64
	var outcomes, prereq []byte
	err := h.DB.QueryRow(c.Request.Context(), `SELECT co.slug,co.status,cv.id,cv.version_number,cv.title,COALESCE(cv.short_description,''),cv.description,cv.difficulty,COALESCE(cv.thumbnail_storage_key,''),cv.estimated_duration_minutes,cv.learning_outcomes,cv.prerequisites,cv.certificate_mode,cv.certificate_price_minor,cv.certificate_currency FROM courses co JOIN LATERAL (SELECT * FROM course_versions WHERE course_id=co.id ORDER BY version_number DESC LIMIT 1) cv ON true WHERE co.id=$1`, id).Scan(&slug, &status, &version, &n, &title, &short, &desc, &diff, &thumb, &mins, &outcomes, &prereq, &cert, &price, &currency)
	if err == pgx.ErrNoRows {
		apiError(c, 404, "COURSE_NOT_FOUND", "Course not found")
		return
	}
	if err != nil {
		apiError(c, 500, "COURSE_UNAVAILABLE", "Could not load course")
		return
	}
	mods, err := h.modulesForVersion(c.Request.Context(), version, true)
	if err != nil {
		apiError(c, 500, "COURSE_UNAVAILABLE", "Could not load curriculum")
		return
	}
	reviewRows, err := h.DB.Query(c.Request.Context(), `SELECT action,COALESCE(message,''),created_at FROM course_review_events WHERE course_id=$1 ORDER BY created_at DESC LIMIT 30`, id)
	if err != nil {
		apiError(c, 500, "COURSE_UNAVAILABLE", "Could not load review history")
		return
	}
	defer reviewRows.Close()
	reviewHistory := make([]gin.H, 0)
	for reviewRows.Next() {
		var action, message string
		var created time.Time
		if err = reviewRows.Scan(&action, &message, &created); err != nil {
			apiError(c, 500, "COURSE_UNAVAILABLE", "Could not load review history")
			return
		}
		reviewHistory = append(reviewHistory, gin.H{"action": action, "message": message, "createdAt": created})
	}
	if reviewRows.Err() != nil {
		apiError(c, 500, "COURSE_UNAVAILABLE", "Could not load review history")
		return
	}
	c.JSON(200, gin.H{"id": id, "slug": slug, "status": status, "versionId": version, "version": n, "title": title, "shortDescription": short, "description": desc, "difficulty": diff, "thumbnailStorageKey": thumb, "durationMinutes": mins, "learningOutcomes": rawJSON(outcomes), "prerequisites": rawJSON(prereq), "certificateMode": cert, "certificatePriceMinor": price, "certificateCurrency": strings.TrimSpace(currency), "modules": mods, "reviewHistory": reviewHistory})
}

func (h *CatalogHandler) UpdateCourse(c *gin.Context) {
	id := c.Param("courseID")
	p, _ := httpapi.PrincipalFrom(c)
	if !h.canAccessCourse(c.Request.Context(), c, id, "courses.edit_assigned", "AUTHOR") {
		apiError(c, 403, "FORBIDDEN", "You are not assigned to this course")
		return
	}
	var in courseInput
	if c.ShouldBindJSON(&in) != nil || !validName(in.Title) || len(strings.TrimSpace(in.Description)) < 20 || !validCourseInput(&in) {
		apiError(c, 400, "INVALID_COURSE", "Course details are invalid")
		return
	}
	if key := strings.TrimSpace(in.ThumbnailStorageKey); key != "" {
		var valid bool
		if err := h.DB.QueryRow(c.Request.Context(), `SELECT EXISTS(SELECT 1 FROM course_assets WHERE course_id=$1 AND storage_key=$2 AND status='AVAILABLE')`, id, key).Scan(&valid); err != nil || !valid {
			apiError(c, 400, "INVALID_ASSET_REFERENCE", "Thumbnail storage key must reference a verified asset owned by this course")
			return
		}
	}
	tx, err := h.DB.Begin(c.Request.Context())
	if err != nil {
		apiError(c, 500, "COURSE_UPDATE_FAILED", "Could not update course")
		return
	}
	defer tx.Rollback(c.Request.Context())
	var version string
	err = tx.QueryRow(c.Request.Context(), `SELECT cv.id FROM courses co JOIN course_versions cv ON cv.course_id=co.id WHERE co.id=$1 AND co.status IN ('DRAFT','CHANGES_REQUESTED') ORDER BY cv.version_number DESC LIMIT 1 FOR UPDATE OF co`, id).Scan(&version)
	if err == nil {
		_, err = tx.Exec(c.Request.Context(), `UPDATE course_versions SET title=$2,short_description=NULLIF($3,''),description=$4,difficulty=$5,thumbnail_storage_key=NULLIF($6,''),estimated_duration_minutes=$7,learning_outcomes=$8::jsonb,prerequisites=$9::jsonb,certificate_mode=$10,certificate_price_minor=$11,certificate_currency=$12 WHERE id=$1 AND published_at IS NULL`, version, strings.TrimSpace(in.Title), strings.TrimSpace(in.ShortDescription), strings.TrimSpace(in.Description), strings.ToUpper(in.Difficulty), strings.TrimSpace(in.ThumbnailStorageKey), in.EstimatedDurationMinutes, jsonBytes(in.LearningOutcomes), jsonBytes(in.Prerequisites), in.CertificateMode, in.CertificatePriceMinor, in.CertificateCurrency)
	}
	if err == nil {
		_, err = tx.Exec(c.Request.Context(), `UPDATE courses SET updated_at=now() WHERE id=$1`, id)
	}
	if err == nil && in.CategoryIDs != nil {
		err = replaceCategories(c.Request.Context(), tx, version, *in.CategoryIDs)
	}
	if err == nil {
		_, err = tx.Exec(c.Request.Context(), `INSERT INTO audit_logs(actor_user_id,action,resource_type,resource_id,reason) VALUES($1,'catalog.course.updated','course',$2,'Draft course metadata updated')`, p.UserID, id)
	}
	if err != nil {
		if errors.Is(err, errInvalidCategory) {
			apiError(c, 400, "INVALID_CATEGORY", "One or more selected categories are missing or inactive")
			return
		}
		writeDBError(c, err, "COURSE_UPDATE_FAILED")
		return
	}
	if err = tx.Commit(c.Request.Context()); err != nil {
		apiError(c, 500, "COURSE_UPDATE_FAILED", "Could not update course")
		return
	}
	c.JSON(200, gin.H{"updated": true, "versionId": version})
}

func (h *CatalogHandler) CreateModule(c *gin.Context) {
	courseID := c.Param("courseID")
	if !h.canAccessCourse(c.Request.Context(), c, courseID, "courses.edit_assigned", "AUTHOR") {
		apiError(c, 403, "FORBIDDEN", "You are not assigned to this course")
		return
	}
	var in moduleInput
	if c.ShouldBindJSON(&in) != nil || !validName(in.Title) {
		apiError(c, 400, "INVALID_MODULE", "A module title is required")
		return
	}
	var id string
	err := h.DB.QueryRow(c.Request.Context(), `INSERT INTO course_modules(course_version_id,title,description,sort_order,is_required) SELECT cv.id,$2,NULLIF($3,''),$4,$5 FROM courses co JOIN LATERAL(SELECT id FROM course_versions WHERE course_id=co.id ORDER BY version_number DESC LIMIT 1) cv ON true WHERE co.id=$1 AND co.status IN ('DRAFT','CHANGES_REQUESTED') RETURNING id`, courseID, strings.TrimSpace(in.Title), strings.TrimSpace(in.Description), in.SortOrder, in.IsRequired).Scan(&id)
	if err != nil {
		writeDBError(c, err, "MODULE_CREATE_FAILED")
		return
	}
	h.audit(c, "catalog.module.created", "module", id, "Course module created")
	c.JSON(201, gin.H{"id": id})
}

func (h *CatalogHandler) CreateLesson(c *gin.Context) {
	moduleID := c.Param("moduleID")
	var in lessonInput
	if c.ShouldBindJSON(&in) != nil || !validName(in.Title) || !validLessonType(in.Type) || in.DurationMinutes < 0 {
		apiError(c, 400, "INVALID_LESSON", "Lesson details are invalid")
		return
	}
	p, _ := httpapi.PrincipalFrom(c)
	if !h.canAccessModule(c.Request.Context(), p.UserID, moduleID) {
		apiError(c, 403, "FORBIDDEN", "You are not assigned to this course")
		return
	}
	if in.Content == nil {
		in.Content = map[string]any{"schemaVersion": 1, "blocks": []any{}}
	}
	if !validContent(in.Content) {
		apiError(c, 400, "INVALID_CONTENT", "Lesson content must use schemaVersion 1 with supported structured blocks")
		return
	}
	var courseID string
	if err := h.DB.QueryRow(c.Request.Context(), `SELECT cv.course_id FROM course_modules m JOIN course_versions cv ON cv.id=m.course_version_id WHERE m.id=$1`, moduleID).Scan(&courseID); err != nil {
		apiError(c, 404, "MODULE_NOT_FOUND", "Course module not found")
		return
	}
	if err := h.validateContentReferences(c.Request.Context(), courseID, in.Content); err != nil {
		apiError(c, 400, "INVALID_CONTENT_REFERENCE", "Lesson content references an asset or resource outside this course")
		return
	}
	in.Slug = strings.ToLower(strings.TrimSpace(in.Slug))
	if in.Slug == "" {
		in.Slug = slugify(in.Title)
	}
	if !slugPattern.MatchString(in.Slug) {
		apiError(c, 400, "INVALID_SLUG", "Lesson slug is invalid")
		return
	}
	tx, err := h.DB.Begin(c.Request.Context())
	if err != nil {
		apiError(c, 500, "LESSON_CREATE_FAILED", "Could not create lesson")
		return
	}
	defer tx.Rollback(c.Request.Context())
	var id, ver string
	err = tx.QueryRow(c.Request.Context(), `INSERT INTO lessons(module_id,slug,sort_order,is_required) SELECT m.id,$2,$3,$4 FROM course_modules m JOIN courses co ON co.id=(SELECT course_id FROM course_versions WHERE id=m.course_version_id) WHERE m.id=$1 AND co.status IN ('DRAFT','CHANGES_REQUESTED') RETURNING id`, moduleID, in.Slug, in.SortOrder, in.IsRequired).Scan(&id)
	if err == nil {
		err = tx.QueryRow(c.Request.Context(), `INSERT INTO lesson_versions(lesson_id,version_number,title,summary,lesson_type,estimated_duration_minutes,content,created_by) VALUES($1,1,$2,NULLIF($3,''),$4,$5,$6::jsonb,$7) RETURNING id`, id, strings.TrimSpace(in.Title), strings.TrimSpace(in.Summary), strings.ToUpper(in.Type), in.DurationMinutes, jsonBytes(in.Content), p.UserID).Scan(&ver)
	}
	if err != nil {
		writeDBError(c, err, "LESSON_CREATE_FAILED")
		return
	}
	if err = tx.Commit(c.Request.Context()); err != nil {
		apiError(c, 500, "LESSON_CREATE_FAILED", "Could not create lesson")
		return
	}
	h.audit(c, "catalog.lesson.created", "lesson", id, "Initial lesson content version created")
	c.JSON(201, gin.H{"id": id, "versionId": ver})
}

func (h *CatalogHandler) SubmitForReview(c *gin.Context) {
	id := c.Param("courseID")
	p, _ := httpapi.PrincipalFrom(c)
	if !h.canAccessCourse(c.Request.Context(), c, id, "courses.edit_assigned", "AUTHOR") {
		apiError(c, 403, "FORBIDDEN", "You are not assigned to this course")
		return
	}
	tx, err := h.DB.Begin(c.Request.Context())
	if err != nil {
		apiError(c, 500, "SUBMIT_FAILED", "Could not submit course")
		return
	}
	defer tx.Rollback(c.Request.Context())
	var ver string
	err = tx.QueryRow(c.Request.Context(), `SELECT cv.id FROM courses co JOIN course_versions cv ON cv.course_id=co.id WHERE co.id=$1 AND co.status IN ('DRAFT','CHANGES_REQUESTED') ORDER BY cv.version_number DESC LIMIT 1 FOR UPDATE OF co`, id).Scan(&ver)
	if err == nil {
		var title, desc string
		err = tx.QueryRow(c.Request.Context(), `SELECT title,description FROM course_versions WHERE id=$1`, ver).Scan(&title, &desc)
		if err == nil && (!validName(title) || len(strings.TrimSpace(desc)) < 20) {
			err = errors.New("course requires a title and meaningful description")
		}
	}
	if err == nil {
		var count int
		err = tx.QueryRow(c.Request.Context(), `SELECT count(*) FROM course_modules WHERE course_version_id=$1`, ver).Scan(&count)
		if err == nil && count == 0 {
			err = errors.New("course must contain at least one module")
		}
	}
	if err == nil {
		var lessonCount int
		err = tx.QueryRow(c.Request.Context(), `SELECT count(*) FROM lessons l JOIN course_modules m ON m.id=l.module_id WHERE m.course_version_id=$1`, ver).Scan(&lessonCount)
		if err == nil && lessonCount == 0 {
			err = errors.New("course must contain at least one lesson")
		}
	}
	if err == nil {
		_, err = tx.Exec(c.Request.Context(), `UPDATE courses SET status='IN_REVIEW',updated_at=now() WHERE id=$1`, id)
	}
	if err == nil {
		_, err = tx.Exec(c.Request.Context(), `INSERT INTO course_review_events(course_id,course_version_id,actor_user_id,action) VALUES($1,$2,$3,'SUBMITTED')`, id, ver, p.UserID)
	}
	if err == nil {
		_, err = tx.Exec(c.Request.Context(), `INSERT INTO audit_logs(actor_user_id,action,resource_type,resource_id,reason) VALUES($1,'catalog.course.submitted','course',$2,'Submitted for review')`, p.UserID, id)
	}
	if err != nil {
		apiError(c, 409, "SUBMIT_FAILED", err.Error())
		return
	}
	if err = tx.Commit(c.Request.Context()); err != nil {
		apiError(c, 500, "SUBMIT_FAILED", "Could not submit course")
		return
	}
	c.JSON(200, gin.H{"status": "IN_REVIEW"})
}

func (h *CatalogHandler) ReviewQueue(c *gin.Context) {
	p, _ := httpapi.PrincipalFrom(c)
	rows, err := h.DB.Query(c.Request.Context(), `SELECT co.id,co.slug,cv.title,cv.version_number,co.updated_at FROM courses co JOIN LATERAL(SELECT * FROM course_versions WHERE course_id=co.id ORDER BY version_number DESC LIMIT 1) cv ON true WHERE co.status='IN_REVIEW' AND (EXISTS(SELECT 1 FROM course_staff cs WHERE cs.course_id=co.id AND cs.user_id=$1 AND cs.assignment_role IN ('REVIEWER','MANAGER')) OR EXISTS(SELECT 1 FROM user_roles ur JOIN roles r ON r.id=ur.role_id WHERE ur.user_id=$1 AND r.code IN ('ADMIN','SUPER_ADMIN'))) ORDER BY co.updated_at`, p.UserID)
	if err != nil {
		apiError(c, 500, "REVIEW_QUEUE_FAILED", "Could not load review queue")
		return
	}
	defer rows.Close()
	out := make([]gin.H, 0)
	for rows.Next() {
		var id, slug, title string
		var v int
		var updated time.Time
		if rows.Scan(&id, &slug, &title, &v, &updated) == nil {
			out = append(out, gin.H{"id": id, "slug": slug, "title": title, "version": v, "status": "IN_REVIEW", "updatedAt": updated})
		}
	}
	c.JSON(200, out)
}

func (h *CatalogHandler) RequestChanges(c *gin.Context) { h.reviewDecision(c, "CHANGES_REQUESTED") }
func (h *CatalogHandler) ApproveCourse(c *gin.Context)  { h.reviewDecision(c, "APPROVED") }
func (h *CatalogHandler) reviewDecision(c *gin.Context, action string) {
	id := c.Param("courseID")
	p, _ := httpapi.PrincipalFrom(c)
	var in reviewInput
	_ = c.ShouldBindJSON(&in)
	if action == "CHANGES_REQUESTED" && len(strings.TrimSpace(in.Message)) < 5 {
		apiError(c, 400, "REVIEW_MESSAGE_REQUIRED", "Explain what needs to change")
		return
	}
	if !h.canReviewCourse(c.Request.Context(), p.UserID, id) {
		apiError(c, 403, "FORBIDDEN", "You are not assigned as a reviewer for this course")
		return
	}
	tx, err := h.DB.Begin(c.Request.Context())
	if err != nil {
		apiError(c, 500, "REVIEW_FAILED", "Could not record review")
		return
	}
	defer tx.Rollback(c.Request.Context())
	var ver string
	err = tx.QueryRow(c.Request.Context(), `SELECT cv.id FROM courses co JOIN LATERAL(SELECT id FROM course_versions WHERE course_id=co.id ORDER BY version_number DESC LIMIT 1) cv ON true WHERE co.id=$1 AND co.status='IN_REVIEW' FOR UPDATE OF co`, id).Scan(&ver)
	if err == nil {
		next := "APPROVED"
		if action == "CHANGES_REQUESTED" {
			next = "CHANGES_REQUESTED"
		}
		_, err = tx.Exec(c.Request.Context(), `UPDATE courses SET status=$2,updated_at=now() WHERE id=$1`, id, next)
	}
	if err == nil {
		_, err = tx.Exec(c.Request.Context(), `INSERT INTO course_review_events(course_id,course_version_id,actor_user_id,action,message) VALUES($1,$2,$3,$4,NULLIF($5,''))`, id, ver, p.UserID, action, strings.TrimSpace(in.Message))
	}
	if err == nil {
		_, err = tx.Exec(c.Request.Context(), `INSERT INTO audit_logs(actor_user_id,action,resource_type,resource_id,reason) VALUES($1,$2,'course',$3,$4)`, p.UserID, "catalog.course."+strings.ToLower(action), id, strings.TrimSpace(in.Message))
	}
	if err != nil {
		writeDBError(c, err, "REVIEW_FAILED")
		return
	}
	if err = tx.Commit(c.Request.Context()); err != nil {
		apiError(c, 500, "REVIEW_FAILED", "Could not record review")
		return
	}
	c.JSON(200, gin.H{"status": action})
}

func (h *CatalogHandler) PublishCourse(c *gin.Context) {
	id := c.Param("courseID")
	p, _ := httpapi.PrincipalFrom(c)
	tx, err := h.DB.Begin(c.Request.Context())
	if err != nil {
		apiError(c, 500, "PUBLISH_FAILED", "Could not publish course")
		return
	}
	defer tx.Rollback(c.Request.Context())
	var ver string
	err = tx.QueryRow(c.Request.Context(), `SELECT cv.id FROM courses co JOIN LATERAL(SELECT id FROM course_versions WHERE course_id=co.id ORDER BY version_number DESC LIMIT 1) cv ON true WHERE co.id=$1 AND co.status='APPROVED' FOR UPDATE OF co`, id).Scan(&ver)
	if err == nil {
		_, err = tx.Exec(c.Request.Context(), `UPDATE course_versions SET published_at=now(),published_by=$2 WHERE id=$1 AND published_at IS NULL`, ver, p.UserID)
	}
	if err == nil {
		_, err = tx.Exec(c.Request.Context(), `UPDATE courses SET status='PUBLISHED',current_published_version_id=$2,certificate_mode=(SELECT certificate_mode FROM course_versions WHERE id=$2),certificate_price_minor=(SELECT certificate_price_minor FROM course_versions WHERE id=$2),certificate_currency=(SELECT certificate_currency FROM course_versions WHERE id=$2),updated_at=now() WHERE id=$1`, id, ver)
	}
	if err == nil {
		_, err = tx.Exec(c.Request.Context(), `INSERT INTO course_review_events(course_id,course_version_id,actor_user_id,action) VALUES($1,$2,$3,'PUBLISHED')`, id, ver, p.UserID)
	}
	if err == nil {
		_, err = tx.Exec(c.Request.Context(), `INSERT INTO audit_logs(actor_user_id,action,resource_type,resource_id,reason) VALUES($1,'catalog.course.published','course',$2,'Approved course published')`, p.UserID, id)
	}
	if err != nil {
		writeDBError(c, err, "PUBLISH_FAILED")
		return
	}
	if err = tx.Commit(c.Request.Context()); err != nil {
		apiError(c, 500, "PUBLISH_FAILED", "Could not publish course")
		return
	}
	c.JSON(200, gin.H{"status": "PUBLISHED", "versionId": ver})
}

func (h *CatalogHandler) AssignStaff(c *gin.Context) {
	id := c.Param("courseID")
	var in staffInput
	if c.ShouldBindJSON(&in) != nil || !uuidPattern.MatchString(in.UserID) || (in.Role != "AUTHOR" && in.Role != "REVIEWER" && in.Role != "MANAGER") {
		apiError(c, 400, "INVALID_ASSIGNMENT", "Provide a userId and AUTHOR, REVIEWER or MANAGER role")
		return
	}
	p, _ := httpapi.PrincipalFrom(c)
	tag, err := h.DB.Exec(c.Request.Context(), `INSERT INTO course_staff(course_id,user_id,assignment_role,assigned_by) SELECT $1,u.id,$3,$4 FROM users u WHERE u.id=$2 AND u.status='ACTIVE' AND (EXISTS(SELECT 1 FROM user_roles ur JOIN roles r ON r.id=ur.role_id WHERE ur.user_id=u.id AND r.code IN (CASE WHEN $3='AUTHOR' THEN 'COURSE_AUTHOR' WHEN $3='REVIEWER' THEN 'COURSE_REVIEWER' ELSE 'ADMIN' END,'ADMIN','SUPER_ADMIN'))) ON CONFLICT(course_id,user_id,assignment_role) DO UPDATE SET assigned_by=EXCLUDED.assigned_by,assigned_at=now()`, id, in.UserID, in.Role, p.UserID)
	if err != nil {
		writeDBError(c, err, "ASSIGNMENT_FAILED")
		return
	}
	if tag.RowsAffected() == 0 {
		apiError(c, 404, "USER_OR_COURSE_NOT_FOUND", "Active user or course not found")
		return
	}
	h.audit(c, "catalog.course.staff_assigned", "course", id, "Assigned "+in.Role)
	c.JSON(201, gin.H{"assigned": true})
}

// AssignableStaff returns active internal users eligible for the requested assignment role.
// It deliberately excludes public learners and never exposes password or session data.
func (h *CatalogHandler) AssignableStaff(c *gin.Context) {
	role := strings.ToUpper(strings.TrimSpace(c.Query("role")))
	if role != "AUTHOR" && role != "REVIEWER" && role != "MANAGER" {
		apiError(c, 400, "INVALID_ASSIGNMENT_ROLE", "Role must be AUTHOR, REVIEWER or MANAGER")
		return
	}
	query := strings.TrimSpace(c.Query("q"))
	if len(query) > 100 {
		apiError(c, 400, "INVALID_QUERY", "Search query is too long")
		return
	}
	roleCode := map[string]string{"AUTHOR": "COURSE_AUTHOR", "REVIEWER": "COURSE_REVIEWER", "MANAGER": "ADMIN"}[role]
	rows, err := h.DB.Query(c.Request.Context(), `SELECT u.id,u.email,COALESCE(u.first_name,''),COALESCE(u.last_name,''),COALESCE((SELECT r.code FROM user_roles ur JOIN roles r ON r.id=ur.role_id WHERE ur.user_id=u.id ORDER BY CASE r.code WHEN 'SUPER_ADMIN' THEN 0 WHEN 'ADMIN' THEN 1 WHEN 'COURSE_REVIEWER' THEN 2 WHEN 'COURSE_AUTHOR' THEN 3 ELSE 4 END LIMIT 1),'LEARNER')
		FROM users u
		WHERE u.status='ACTIVE' AND EXISTS(SELECT 1 FROM user_roles ur JOIN roles r ON r.id=ur.role_id WHERE ur.user_id=u.id AND r.code IN ($1,'ADMIN','SUPER_ADMIN'))
		AND ($2='' OR u.email ILIKE '%' || $2 || '%' OR COALESCE(u.first_name,'') ILIKE '%' || $2 || '%' OR COALESCE(u.last_name,'') ILIKE '%' || $2 || '%')
		ORDER BY u.email LIMIT 50`, roleCode, query)
	if err != nil {
		apiError(c, 500, "STAFF_UNAVAILABLE", "Could not load eligible staff")
		return
	}
	defer rows.Close()
	out := make([]gin.H, 0)
	for rows.Next() {
		var id, email, first, last, role string
		if err := rows.Scan(&id, &email, &first, &last, &role); err != nil {
			apiError(c, 500, "STAFF_UNAVAILABLE", "Could not load eligible staff")
			return
		}
		out = append(out, gin.H{"id": id, "email": email, "firstName": first, "lastName": last, "role": role})
	}
	if rows.Err() != nil {
		apiError(c, 500, "STAFF_UNAVAILABLE", "Could not load eligible staff")
		return
	}
	c.JSON(200, out)
}

// CourseStaff returns the course's current internal author/reviewer/manager assignments.
func (h *CatalogHandler) CourseStaff(c *gin.Context) {
	id := c.Param("courseID")
	rows, err := h.DB.Query(c.Request.Context(), `SELECT cs.user_id,u.email,COALESCE(u.first_name,''),COALESCE(u.last_name,''),cs.assignment_role,cs.assigned_at,COALESCE(a.email,'')
		FROM course_staff cs JOIN users u ON u.id=cs.user_id LEFT JOIN users a ON a.id=cs.assigned_by
		WHERE cs.course_id=$1 ORDER BY cs.assignment_role,u.email`, id)
	if err != nil {
		writeDBError(c, err, "STAFF_UNAVAILABLE")
		return
	}
	defer rows.Close()
	out := make([]gin.H, 0)
	for rows.Next() {
		var uid, email, first, last, role, assignedBy string
		var assignedAt time.Time
		if err := rows.Scan(&uid, &email, &first, &last, &role, &assignedAt, &assignedBy); err != nil {
			apiError(c, 500, "STAFF_UNAVAILABLE", "Could not load course staff")
			return
		}
		out = append(out, gin.H{"userId": uid, "email": email, "firstName": first, "lastName": last, "role": role, "assignedAt": assignedAt, "assignedBy": assignedBy})
	}
	if rows.Err() != nil {
		apiError(c, 500, "STAFF_UNAVAILABLE", "Could not load course staff")
		return
	}
	c.JSON(200, out)
}

func (h *CatalogHandler) RemoveStaff(c *gin.Context) {
	courseID, userID, role := c.Param("courseID"), c.Param("userID"), strings.ToUpper(c.Param("role"))
	if !uuidPattern.MatchString(userID) || (role != "AUTHOR" && role != "REVIEWER" && role != "MANAGER") {
		apiError(c, 400, "INVALID_ASSIGNMENT", "Invalid staff assignment")
		return
	}
	tag, err := h.DB.Exec(c.Request.Context(), `DELETE FROM course_staff WHERE course_id=$1 AND user_id=$2 AND assignment_role=$3`, courseID, userID, role)
	if err != nil {
		writeDBError(c, err, "ASSIGNMENT_REMOVE_FAILED")
		return
	}
	if tag.RowsAffected() == 0 {
		apiError(c, 404, "ASSIGNMENT_NOT_FOUND", "Staff assignment not found")
		return
	}
	p, _ := httpapi.PrincipalFrom(c)
	h.auditActor(p.UserID, "catalog.course.staff_unassigned", "course", courseID, "Removed "+role+" assignment")
	c.JSON(200, gin.H{"removed": true})
}

func (h *CatalogHandler) ArchiveCourse(c *gin.Context) {
	id := c.Param("courseID")
	p, _ := httpapi.PrincipalFrom(c)
	tag, err := h.DB.Exec(c.Request.Context(), `UPDATE courses SET status='ARCHIVED',updated_at=now() WHERE id=$1 AND status IN ('PUBLISHED','DRAFT','IN_REVIEW','APPROVED','CHANGES_REQUESTED')`, id)
	if err != nil {
		writeDBError(c, err, "ARCHIVE_FAILED")
		return
	}
	if tag.RowsAffected() == 0 {
		apiError(c, 404, "COURSE_NOT_FOUND", "Course not found or cannot be archived")
		return
	}
	h.auditActor(p.UserID, "catalog.course.archived", "course", id, "Course archived")
	c.JSON(200, gin.H{"status": "ARCHIVED"})
}

func (h *CatalogHandler) modulesForVersion(ctx context.Context, version string, includeContent bool) ([]gin.H, error) {
	rows, err := h.DB.Query(ctx, `SELECT id,title,COALESCE(description,''),sort_order,is_required FROM course_modules WHERE course_version_id=$1 ORDER BY sort_order`, version)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]gin.H, 0)
	for rows.Next() {
		var id, title, desc string
		var order int
		var required bool
		if err = rows.Scan(&id, &title, &desc, &order, &required); err != nil {
			return nil, err
		}
		lessons, le := h.lessonsForModule(ctx, id, includeContent)
		if le != nil {
			return nil, le
		}
		out = append(out, gin.H{"id": id, "title": title, "description": desc, "sortOrder": order, "orderIndex": order, "isRequired": required, "lessons": lessons})
	}
	return out, rows.Err()
}
func (h *CatalogHandler) lessonsForModule(ctx context.Context, module string, includeContent bool) ([]gin.H, error) {
	rows, err := h.DB.Query(ctx, `SELECT l.id,l.slug,l.sort_order,l.is_required,lv.title,COALESCE(lv.summary,''),lv.lesson_type,lv.estimated_duration_minutes,lv.content,lv.id,COALESCE((SELECT jsonb_agg(jsonb_build_object('id',lr.id,'title',lr.title,'type',lr.resource_type,'url',lr.external_url,'assetId',lr.asset_id) ORDER BY lr.created_at) FROM lesson_resources lr WHERE lr.lesson_version_id=lv.id AND (lr.resource_type='LINK' OR ($2::boolean AND lr.resource_type IN ('FILE','IMAGE')))),'[]'::jsonb) FROM lessons l JOIN LATERAL(SELECT * FROM lesson_versions WHERE lesson_id=l.id ORDER BY version_number DESC LIMIT 1) lv ON true WHERE l.module_id=$1 ORDER BY l.sort_order`, module, includeContent)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]gin.H, 0)
	for rows.Next() {
		var id, slug, title, summary, typ string
		var order, duration int
		var required bool
		var content, resources []byte
		var lessonVersionID string
		if err = rows.Scan(&id, &slug, &order, &required, &title, &summary, &typ, &duration, &content, &lessonVersionID, &resources); err != nil {
			return nil, err
		}
		item := gin.H{"id": id, "slug": slug, "versionId": lessonVersionID, "title": title, "summary": summary, "type": strings.ToLower(typ), "description": summary, "durationMinutes": duration, "sortOrder": order, "orderIndex": order, "isRequired": required, "resources": rawJSON(resources)}
		if includeContent {
			item["content"] = rawJSON(content)
		}
		out = append(out, item)
	}
	return out, rows.Err()
}
func mustUserID(c *gin.Context) string { p, _ := httpapi.PrincipalFrom(c); return p.UserID }
func (h *CatalogHandler) canAccessCourse(ctx context.Context, c *gin.Context, id, permission, assignment string) bool {
	p, ok := httpapi.PrincipalFrom(c)
	if !ok {
		return false
	}
	var allowed bool
	err := h.DB.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM user_roles ur JOIN roles r ON r.id=ur.role_id WHERE ur.user_id=$1 AND r.code IN ('ADMIN','SUPER_ADMIN')) OR EXISTS(SELECT 1 FROM course_staff cs WHERE cs.course_id=$2 AND cs.user_id=$1 AND cs.assignment_role IN ($3,'MANAGER') AND EXISTS(SELECT 1 FROM user_roles ur JOIN role_permissions rp ON rp.role_id=ur.role_id JOIN permissions pm ON pm.id=rp.permission_id WHERE ur.user_id=$1 AND pm.code=$4))`, p.UserID, id, assignment, permission).Scan(&allowed)
	return err == nil && allowed
}
func (h *CatalogHandler) canAccessModule(ctx context.Context, userID, module string) bool {
	var allowed bool
	err := h.DB.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM course_modules m JOIN courses co ON co.id=(SELECT course_id FROM course_versions WHERE id=m.course_version_id) WHERE m.id=$2 AND (EXISTS(SELECT 1 FROM user_roles ur JOIN roles r ON r.id=ur.role_id WHERE ur.user_id=$1 AND r.code IN ('ADMIN','SUPER_ADMIN')) OR (EXISTS(SELECT 1 FROM course_staff cs WHERE cs.course_id=co.id AND cs.user_id=$1 AND cs.assignment_role IN ('AUTHOR','MANAGER')) AND EXISTS(SELECT 1 FROM user_roles ur JOIN role_permissions rp ON rp.role_id=ur.role_id JOIN permissions pm ON pm.id=rp.permission_id WHERE ur.user_id=$1 AND pm.code='courses.edit_assigned'))))`, userID, module).Scan(&allowed)
	return err == nil && allowed
}
func (h *CatalogHandler) canReviewCourse(ctx context.Context, userID, id string) bool {
	var allowed bool
	err := h.DB.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM course_staff WHERE course_id=$2 AND user_id=$1 AND assignment_role IN ('REVIEWER','MANAGER')) OR EXISTS(SELECT 1 FROM user_roles ur JOIN roles r ON r.id=ur.role_id WHERE ur.user_id=$1 AND r.code IN ('ADMIN','SUPER_ADMIN'))`, userID, id).Scan(&allowed)
	return err == nil && allowed
}

var errInvalidCategory = errors.New("category is missing or inactive")

func replaceCategories(ctx context.Context, tx pgx.Tx, versionID string, ids []string) error {
	_, err := tx.Exec(ctx, `DELETE FROM course_version_categories WHERE course_version_id=$1`, versionID)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if !uuidPattern.MatchString(id) {
			return errInvalidCategory
		}
		tag, insertErr := tx.Exec(ctx, `INSERT INTO course_version_categories(course_version_id,category_id) SELECT $1,id FROM categories WHERE id=$2 AND is_active`, versionID, id)
		err = insertErr
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return errInvalidCategory
		}
	}
	return nil
}
func (h *CatalogHandler) audit(c *gin.Context, action, kind, id, reason string) {
	p, _ := httpapi.PrincipalFrom(c)
	h.auditActor(p.UserID, action, kind, id, reason)
}
func (h *CatalogHandler) auditActor(actor, action, kind, id, reason string) {
	_, _ = h.DB.Exec(context.Background(), `INSERT INTO audit_logs(actor_user_id,action,resource_type,resource_id,reason) VALUES($1,$2,$3,$4,$5)`, actor, action, kind, id, reason)
}
func validCourseInput(in *courseInput) bool {
	if in.Difficulty == "" {
		in.Difficulty = "BEGINNER"
	}
	in.Difficulty = strings.ToUpper(in.Difficulty)
	if in.Difficulty != "BEGINNER" && in.Difficulty != "INTERMEDIATE" && in.Difficulty != "ADVANCED" && in.Difficulty != "ALL_LEVELS" {
		return false
	}
	if in.CertificateMode == "" {
		in.CertificateMode = "FREE"
	}
	in.CertificateMode = strings.ToUpper(in.CertificateMode)
	if in.CertificateMode != "DISABLED" && in.CertificateMode != "FREE" && in.CertificateMode != "PAID" {
		return false
	}
	if in.CertificateMode == "PAID" && in.CertificatePriceMinor <= 0 {
		return false
	}
	if in.CertificateMode != "PAID" && in.CertificatePriceMinor != 0 {
		return false
	}
	if in.CertificateCurrency == "" {
		in.CertificateCurrency = "KES"
	}
	in.CertificateCurrency = strings.ToUpper(in.CertificateCurrency)
	return regexp.MustCompile(`^[A-Z]{3}$`).MatchString(in.CertificateCurrency) && in.EstimatedDurationMinutes >= 0 && in.EstimatedDurationMinutes <= 100000
}
func (h *CatalogHandler) validateContentReferences(ctx context.Context, courseID string, content map[string]any) error {
	blocks, ok := content["blocks"].([]any)
	if !ok {
		return errors.New("invalid blocks")
	}
	for _, raw := range blocks {
		block, ok := raw.(map[string]any)
		if !ok {
			return errors.New("invalid block")
		}
		typ, _ := block["type"].(string)
		switch typ {
		case "image":
			assetID, _ := block["assetId"].(string)
			var exists bool
			if assetID == "" {
				return errors.New("image block requires assetId")
			}
			if err := h.DB.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM course_assets WHERE id=$1 AND course_id=$2)`, assetID, courseID).Scan(&exists); err != nil || !exists {
				return errors.New("asset does not belong to course")
			}
		case "resource":
			resourceID, _ := block["resourceId"].(string)
			var exists bool
			if resourceID == "" {
				return errors.New("resource block requires resourceId")
			}
			if err := h.DB.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM lesson_resources lr JOIN lesson_versions lv ON lv.id=lr.lesson_version_id JOIN lessons l ON l.id=lv.lesson_id JOIN course_modules m ON m.id=l.module_id JOIN course_versions cv ON cv.id=m.course_version_id WHERE lr.id=$1 AND cv.course_id=$2)`, resourceID, courseID).Scan(&exists); err != nil || !exists {
				return errors.New("resource does not belong to course")
			}
		}
	}
	return nil
}

func validContent(v map[string]any) bool {
	if v == nil {
		return true
	}
	sv, ok := v["schemaVersion"].(float64)
	if !ok || sv != 1 {
		return false
	}
	blocks, ok := v["blocks"].([]any)
	if !ok || len(blocks) > 200 {
		return false
	}
	allowed := map[string]bool{"heading": true, "paragraph": true, "callout": true, "code": true, "image": true, "resource": true, "list": true, "quote": true}
	for _, b := range blocks {
		m, ok := b.(map[string]any)
		if !ok {
			return false
		}
		typ, _ := m["type"].(string)
		if !allowed[typ] {
			return false
		}
		if len(m) > 12 {
			return false
		}
		if typ == "paragraph" || typ == "heading" {
			if s, ok := m["text"].(string); !ok || len(s) > 20000 {
				return false
			}
		}
		if typ == "code" {
			if s, ok := m["code"].(string); !ok || len(s) > 30000 {
				return false
			}
		}
	}
	return true
}
func validLessonType(s string) bool {
	switch strings.ToUpper(s) {
	case "READING", "ARTICLE", "TUTORIAL", "CODE", "RESOURCE", "KNOWLEDGE_CHECK":
		return true
	}
	return false
}
func validExternalURL(raw string) bool {
	u, err := url.ParseRequestURI(raw)
	return err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != ""
}
func validName(s string) bool {
	return len(strings.TrimSpace(s)) >= 2 && len(strings.TrimSpace(s)) <= 160
}
func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	dash := false
	for _, r := range s {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.Trim(b.String(), "-")
}
func intQuery(c *gin.Context, key string, def int) int {
	v, e := strconv.Atoi(c.Query(key))
	if e != nil {
		return def
	}
	return v
}
func rawJSON(b []byte) any {
	if len(b) == 0 {
		return []any{}
	}
	var v any
	if json.Unmarshal(b, &v) != nil {
		return []any{}
	}
	return v
}
func jsonBytes(v any) string {
	if v == nil {
		return "[]"
	}
	b, err := json.Marshal(v)
	if err != nil {
		return "[]"
	}
	return string(b)
}
func apiError(c *gin.Context, status int, code, message string) {
	c.JSON(status, gin.H{"error": gin.H{"code": code, "message": message}})
}
func writeDBError(c *gin.Context, err error, code string) {
	var pe *pgconn.PgError
	if errors.As(err, &pe) {
		switch pe.Code {
		case "23505":
			apiError(c, 409, "CONFLICT", "A record with these details already exists")
			return
		case "23503":
			apiError(c, 400, "INVALID_REFERENCE", "A referenced record does not exist")
			return
		case "23514":
			apiError(c, 400, "CONSTRAINT_VIOLATION", "The submitted data violates a business rule")
			return
		case "22P02":
			apiError(c, 400, "INVALID_IDENTIFIER", "A supplied identifier is invalid")
			return
		case "55000":
			apiError(c, 409, "PUBLISHED_CONTENT_IMMUTABLE", "Published content cannot be edited; create a new version")
			return
		}
	}
	if errors.Is(err, sql.ErrNoRows) || errors.Is(err, pgx.ErrNoRows) {
		apiError(c, 404, "NOT_FOUND", "Record not found")
		return
	}
	apiError(c, 500, code, "The operation could not be completed")
}
func courseSlug(slug, title string) string {
	slug = strings.ToLower(strings.TrimSpace(slug))
	if slug == "" {
		return slugify(title)
	}
	return slug
}

// CreateDraftVersion clones the current published snapshot into a new editable version.
// The existing published pointer remains live until the replacement is approved and published.
func (h *CatalogHandler) CreateDraftVersion(c *gin.Context) {
	courseID := c.Param("courseID")
	p, _ := httpapi.PrincipalFrom(c)
	if !h.canAccessCourse(c.Request.Context(), c, courseID, "courses.edit_assigned", "AUTHOR") {
		apiError(c, 403, "FORBIDDEN", "You are not assigned to this course")
		return
	}
	tx, err := h.DB.Begin(c.Request.Context())
	if err != nil {
		apiError(c, 500, "VERSION_CREATE_FAILED", "Could not create draft version")
		return
	}
	defer tx.Rollback(c.Request.Context())
	var oldVersion, title, short, desc, difficulty, thumb, certMode, certCurrency string
	var oldNumber, duration int
	var certPrice int64
	var outcomes, prerequisites, completionPolicy []byte
	err = tx.QueryRow(c.Request.Context(), `SELECT cv.id,cv.version_number,cv.title,COALESCE(cv.short_description,''),cv.description,cv.difficulty,COALESCE(cv.thumbnail_storage_key,''),cv.estimated_duration_minutes,cv.learning_outcomes,cv.prerequisites,cv.completion_policy,cv.certificate_mode,cv.certificate_price_minor,cv.certificate_currency FROM courses co JOIN course_versions cv ON cv.id=co.current_published_version_id WHERE co.id=$1 AND co.status='PUBLISHED' FOR UPDATE OF co`, courseID).Scan(&oldVersion, &oldNumber, &title, &short, &desc, &difficulty, &thumb, &duration, &outcomes, &prerequisites, &completionPolicy, &certMode, &certPrice, &certCurrency)
	if err != nil {
		writeDBError(c, err, "VERSION_CREATE_FAILED")
		return
	}
	var newVersion string
	err = tx.QueryRow(c.Request.Context(), `INSERT INTO course_versions(course_id,version_number,title,short_description,description,difficulty,thumbnail_storage_key,estimated_duration_minutes,learning_outcomes,prerequisites,completion_policy,certificate_mode,certificate_price_minor,certificate_currency,created_by,change_summary) VALUES($1,$2,$3,NULLIF($4,''),$5,$6,NULLIF($7,''),$8,$9::jsonb,$10::jsonb,$11::jsonb,$12,$13,$14,$15,'Draft created from latest published version') RETURNING id`, courseID, oldNumber+1, title, short, desc, difficulty, thumb, duration, outcomes, prerequisites, completionPolicy, certMode, certPrice, strings.TrimSpace(certCurrency), p.UserID).Scan(&newVersion)
	if err != nil {
		writeDBError(c, err, "VERSION_CREATE_FAILED")
		return
	}
	_, err = tx.Exec(c.Request.Context(), `INSERT INTO course_version_categories(course_version_id,category_id) SELECT $1,category_id FROM course_version_categories WHERE course_version_id=$2`, newVersion, oldVersion)
	if err != nil {
		apiError(c, 500, "VERSION_CREATE_FAILED", "Could not clone course categories")
		return
	}
	modRows, err := tx.Query(c.Request.Context(), `SELECT id,title,description,sort_order,is_required FROM course_modules WHERE course_version_id=$1 ORDER BY sort_order`, oldVersion)
	if err != nil {
		apiError(c, 500, "VERSION_CREATE_FAILED", "Could not clone curriculum")
		return
	}
	type oldMod struct {
		id, title   string
		description *string
		order       int
		required    bool
	}
	mods := make([]oldMod, 0)
	for modRows.Next() {
		var m oldMod
		if err = modRows.Scan(&m.id, &m.title, &m.description, &m.order, &m.required); err != nil {
			break
		}
		mods = append(mods, m)
	}
	modRows.Close()
	if err != nil {
		apiError(c, 500, "VERSION_CREATE_FAILED", "Could not clone curriculum")
		return
	}
	for _, m := range mods {
		var newMod string
		err = tx.QueryRow(c.Request.Context(), `INSERT INTO course_modules(course_version_id,title,description,sort_order,is_required) VALUES($1,$2,$3,$4,$5) RETURNING id`, newVersion, m.title, m.description, m.order, m.required).Scan(&newMod)
		if err != nil {
			apiError(c, 500, "VERSION_CREATE_FAILED", "Could not clone modules")
			return
		}
		lessonRows, e := tx.Query(c.Request.Context(), `SELECT l.id,l.slug,l.sort_order,l.is_required,lv.version_number,lv.title,lv.summary,lv.lesson_type,lv.estimated_duration_minutes,lv.content FROM lessons l JOIN LATERAL(SELECT * FROM lesson_versions WHERE lesson_id=l.id ORDER BY version_number DESC LIMIT 1) lv ON true WHERE l.module_id=$1 ORDER BY l.sort_order`, m.id)
		if e != nil {
			apiError(c, 500, "VERSION_CREATE_FAILED", "Could not clone lessons")
			return
		}
		type oldLesson struct {
			id, slug          string
			order             int
			required          bool
			version, duration int
			title             string
			summary           *string
			typ               string
			content           []byte
		}
		lessons := make([]oldLesson, 0)
		for lessonRows.Next() {
			var l oldLesson
			if e = lessonRows.Scan(&l.id, &l.slug, &l.order, &l.required, &l.version, &l.title, &l.summary, &l.typ, &l.duration, &l.content); e != nil {
				break
			}
			lessons = append(lessons, l)
		}
		lessonRows.Close()
		if e != nil {
			apiError(c, 500, "VERSION_CREATE_FAILED", "Could not clone lessons")
			return
		}
		for _, l := range lessons {
			var newLesson, newLessonVersion string
			err = tx.QueryRow(c.Request.Context(), `INSERT INTO lessons(module_id,slug,sort_order,is_required) VALUES($1,$2,$3,$4) RETURNING id`, newMod, l.slug, l.order, l.required).Scan(&newLesson)
			if err == nil {
				err = tx.QueryRow(c.Request.Context(), `INSERT INTO lesson_versions(lesson_id,version_number,title,summary,lesson_type,estimated_duration_minutes,content,created_by) VALUES($1,1,$2,$3,$4,$5,$6::jsonb,$7) RETURNING id`, newLesson, l.title, l.summary, l.typ, l.duration, l.content, p.UserID).Scan(&newLessonVersion)
			}
			if err == nil {
				_, err = tx.Exec(c.Request.Context(), `INSERT INTO lesson_resources(lesson_version_id,resource_type,title,storage_key,external_url,mime_type,size_bytes,asset_id) SELECT $2,resource_type,title,storage_key,external_url,mime_type,size_bytes,asset_id FROM lesson_resources WHERE lesson_version_id=(SELECT id FROM lesson_versions WHERE lesson_id=$1 ORDER BY version_number DESC LIMIT 1) AND (resource_type='LINK' OR (asset_id IS NOT NULL AND EXISTS(SELECT 1 FROM course_assets ca WHERE ca.id=lesson_resources.asset_id AND ca.status='AVAILABLE')))`, l.id, newLessonVersion)
			}
			if err != nil {
				apiError(c, 500, "VERSION_CREATE_FAILED", "Could not clone lesson resources")
				return
			}
		}
	}
	_, err = tx.Exec(c.Request.Context(), `UPDATE courses SET status='DRAFT',updated_at=now() WHERE id=$1`, courseID)
	if err == nil {
		_, err = tx.Exec(c.Request.Context(), `INSERT INTO audit_logs(actor_user_id,action,resource_type,resource_id,reason) VALUES($1,'catalog.course.version_created','course',$2,'New draft cloned from published version')`, p.UserID, courseID)
	}
	if err != nil {
		apiError(c, 500, "VERSION_CREATE_FAILED", "Could not finish draft version")
		return
	}
	if err = tx.Commit(c.Request.Context()); err != nil {
		apiError(c, 500, "VERSION_CREATE_FAILED", "Could not create draft version")
		return
	}
	c.JSON(201, gin.H{"versionId": newVersion, "version": oldNumber + 1, "status": "DRAFT", "publishedVersionRemainsAvailable": true})
}

func (h *CatalogHandler) UpdateModule(c *gin.Context) {
	p, _ := httpapi.PrincipalFrom(c)
	moduleID := c.Param("moduleID")
	if !h.canAccessModule(c.Request.Context(), p.UserID, moduleID) {
		apiError(c, 403, "FORBIDDEN", "You are not assigned to this course")
		return
	}
	var in moduleInput
	if c.ShouldBindJSON(&in) != nil || !validName(in.Title) {
		apiError(c, 400, "INVALID_MODULE", "A module title is required")
		return
	}
	tag, err := h.DB.Exec(c.Request.Context(), `UPDATE course_modules SET title=$2,description=NULLIF($3,''),sort_order=$4,is_required=$5 WHERE id=$1 AND EXISTS(SELECT 1 FROM course_versions cv JOIN courses co ON co.id=cv.course_id WHERE cv.id=course_modules.course_version_id AND co.status IN ('DRAFT','CHANGES_REQUESTED'))`, moduleID, strings.TrimSpace(in.Title), strings.TrimSpace(in.Description), in.SortOrder, in.IsRequired)
	if err != nil {
		writeDBError(c, err, "MODULE_UPDATE_FAILED")
		return
	}
	if tag.RowsAffected() == 0 {
		apiError(c, 409, "MODULE_NOT_EDITABLE", "Module not found or its course is not editable")
		return
	}
	h.audit(c, "catalog.module.updated", "module", moduleID, "Draft module updated")
	c.JSON(200, gin.H{"updated": true})
}

func (h *CatalogHandler) UpdateLesson(c *gin.Context) {
	p, _ := httpapi.PrincipalFrom(c)
	lessonID := c.Param("lessonID")
	var in lessonInput
	if c.ShouldBindJSON(&in) != nil || !validName(in.Title) || !validLessonType(in.Type) || in.DurationMinutes < 0 || !validContent(in.Content) {
		apiError(c, 400, "INVALID_LESSON", "Lesson details or structured content are invalid")
		return
	}
	if in.Content == nil {
		in.Content = map[string]any{"schemaVersion": 1, "blocks": []any{}}
	}
	var allowed bool
	var courseID string
	err := h.DB.QueryRow(c.Request.Context(), `SELECT co.id, (co.status IN ('DRAFT','CHANGES_REQUESTED') AND ((EXISTS(SELECT 1 FROM course_staff cs WHERE cs.course_id=co.id AND cs.user_id=$1 AND cs.assignment_role IN ('AUTHOR','MANAGER')) AND EXISTS(SELECT 1 FROM user_roles ur JOIN role_permissions rp ON rp.role_id=ur.role_id JOIN permissions pm ON pm.id=rp.permission_id WHERE ur.user_id=$1 AND pm.code='courses.edit_assigned')) OR EXISTS(SELECT 1 FROM user_roles ur JOIN roles r ON r.id=ur.role_id WHERE ur.user_id=$1 AND r.code IN ('ADMIN','SUPER_ADMIN')))) FROM lessons l JOIN course_modules m ON m.id=l.module_id JOIN courses co ON co.id=(SELECT course_id FROM course_versions WHERE id=m.course_version_id) WHERE l.id=$2`, p.UserID, lessonID).Scan(&courseID, &allowed)
	if err != nil || !allowed {
		apiError(c, 403, "FORBIDDEN", "Lesson is not editable by this account")
		return
	}
	if err := h.validateContentReferences(c.Request.Context(), courseID, in.Content); err != nil {
		apiError(c, 400, "INVALID_CONTENT_REFERENCE", "Lesson content references an asset or resource outside this course")
		return
	}
	tx, err := h.DB.Begin(c.Request.Context())
	if err != nil {
		apiError(c, 500, "LESSON_UPDATE_FAILED", "Could not update lesson")
		return
	}
	defer tx.Rollback(c.Request.Context())
	var next int
	var previousVersion string
	err = tx.QueryRow(c.Request.Context(), `SELECT COALESCE(max(version_number),0)+1,(SELECT id FROM lesson_versions WHERE lesson_id=$1 ORDER BY version_number DESC LIMIT 1) FROM lesson_versions WHERE lesson_id=$1`, lessonID).Scan(&next, &previousVersion)
	if err == nil {
		_, err = tx.Exec(c.Request.Context(), `UPDATE lessons SET slug=$2,sort_order=$3,is_required=$4 WHERE id=$1`, lessonID, courseSlug(in.Slug, in.Title), in.SortOrder, in.IsRequired)
	}
	var newLessonVersion string
	if err == nil {
		err = tx.QueryRow(c.Request.Context(), `INSERT INTO lesson_versions(lesson_id,version_number,title,summary,lesson_type,estimated_duration_minutes,content,created_by) VALUES($1,$2,$3,NULLIF($4,''),$5,$6,$7::jsonb,$8) RETURNING id`, lessonID, next, strings.TrimSpace(in.Title), strings.TrimSpace(in.Summary), strings.ToUpper(in.Type), in.DurationMinutes, jsonBytes(in.Content), p.UserID).Scan(&newLessonVersion)
	}
	if err == nil && previousVersion != "" {
		_, err = tx.Exec(c.Request.Context(), `INSERT INTO lesson_resources(lesson_version_id,resource_type,title,storage_key,external_url,mime_type,size_bytes,asset_id) SELECT $2,resource_type,title,storage_key,external_url,mime_type,size_bytes,asset_id FROM lesson_resources WHERE lesson_version_id=$1 AND (resource_type='LINK' OR (asset_id IS NOT NULL AND EXISTS(SELECT 1 FROM course_assets ca WHERE ca.id=lesson_resources.asset_id AND ca.status='AVAILABLE')))`, previousVersion, newLessonVersion)
	}
	if err != nil {
		writeDBError(c, err, "LESSON_UPDATE_FAILED")
		return
	}
	if err = tx.Commit(c.Request.Context()); err != nil {
		apiError(c, 500, "LESSON_UPDATE_FAILED", "Could not update lesson")
		return
	}
	h.audit(c, "catalog.lesson.updated", "lesson", lessonID, "New immutable draft lesson version created")
	c.JSON(200, gin.H{"updated": true, "version": next})
}

func (h *CatalogHandler) AddLessonLink(c *gin.Context) {
	p, _ := httpapi.PrincipalFrom(c)
	lessonVersionID := c.Param("lessonVersionID")
	var in struct {
		Title string `json:"title"`
		URL   string `json:"url"`
	}
	if c.ShouldBindJSON(&in) != nil || !validName(in.Title) || len(in.URL) > 2048 || !validExternalURL(in.URL) {
		apiError(c, 400, "INVALID_RESOURCE", "Provide a title and valid HTTP(S) resource URL")
		return
	}
	var allowed bool
	err := h.DB.QueryRow(c.Request.Context(), `SELECT EXISTS(SELECT 1 FROM lesson_versions lv JOIN lessons l ON l.id=lv.lesson_id JOIN course_modules m ON m.id=l.module_id JOIN courses co ON co.id=(SELECT course_id FROM course_versions WHERE id=m.course_version_id) WHERE lv.id=$2 AND co.status IN ('DRAFT','CHANGES_REQUESTED') AND ((EXISTS(SELECT 1 FROM course_staff cs WHERE cs.course_id=co.id AND cs.user_id=$1 AND cs.assignment_role IN ('AUTHOR','MANAGER')) AND EXISTS(SELECT 1 FROM user_roles ur JOIN role_permissions rp ON rp.role_id=ur.role_id JOIN permissions pm ON pm.id=rp.permission_id WHERE ur.user_id=$1 AND pm.code='courses.edit_assigned')) OR EXISTS(SELECT 1 FROM user_roles ur JOIN roles r ON r.id=ur.role_id WHERE ur.user_id=$1 AND r.code IN ('ADMIN','SUPER_ADMIN'))))`, p.UserID, lessonVersionID).Scan(&allowed)
	if err != nil || !allowed {
		apiError(c, 403, "FORBIDDEN", "Lesson version is not editable by this account")
		return
	}
	var id string
	err = h.DB.QueryRow(c.Request.Context(), `INSERT INTO lesson_resources(lesson_version_id,resource_type,title,external_url) VALUES($1,'LINK',$2,$3) RETURNING id`, lessonVersionID, strings.TrimSpace(in.Title), strings.TrimSpace(in.URL)).Scan(&id)
	if err != nil {
		writeDBError(c, err, "RESOURCE_CREATE_FAILED")
		return
	}
	h.audit(c, "catalog.lesson_resource.created", "lesson_resource", id, "External lesson link added")
	c.JSON(201, gin.H{"id": id, "type": "LINK"})
}
