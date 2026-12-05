package handlers

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/courverse/courverse-api/internal/httpapi"
	"github.com/courverse/courverse-api/internal/storage"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

const maxCourseAssetBytes int64 = 50 << 20

type AssetHandler struct {
	DB            *pgxpool.Pool
	Storage       *storage.S3
	ClamAVAddress string
}

type assetUploadInput struct {
	FileName    string `json:"fileName"`
	ContentType string `json:"contentType"`
	SizeBytes   int64  `json:"sizeBytes"`
}
type assetAttachInput struct {
	AssetID string `json:"assetId"`
	Title   string `json:"title"`
}

func (h *AssetHandler) UploadURL(c *gin.Context) {
	if h.Storage == nil {
		apiError(c, 503, "ASSET_STORAGE_UNAVAILABLE", "Course file storage is not configured")
		return
	}
	if err := h.Storage.BucketReady(c.Request.Context()); err != nil {
		apiError(c, 503, "ASSET_STORAGE_UNAVAILABLE", "Configured asset bucket is not ready")
		return
	}
	courseID := c.Param("courseID")
	if !uuidPattern.MatchString(courseID) {
		apiError(c, 400, "INVALID_COURSE", "Invalid course identifier")
		return
	}
	p, _ := httpapi.PrincipalFrom(c)
	if !h.canEditCourse(c.Request.Context(), p.UserID, courseID) {
		apiError(c, 403, "FORBIDDEN", "You are not assigned to edit this course")
		return
	}
	// Opportunistically expire abandoned uploads and remove their private objects.
	expiredRows, cleanupErr := h.DB.Query(c.Request.Context(), `SELECT id,storage_key FROM course_assets WHERE status IN ('UPLOADING','VERIFYING') AND expires_at<=now() ORDER BY expires_at LIMIT 100`)
	if cleanupErr == nil {
		for expiredRows.Next() {
			var expiredID, expiredKey string
			if expiredRows.Scan(&expiredID, &expiredKey) == nil {
				if h.Storage.Remove(c.Request.Context(), expiredKey) == nil {
					_, _ = h.DB.Exec(c.Request.Context(), `UPDATE course_assets SET status='EXPIRED' WHERE id=$1 AND status IN ('UPLOADING','VERIFYING')`, expiredID)
				}
			}
		}
		expiredRows.Close()
	}
	var in assetUploadInput
	if c.ShouldBindJSON(&in) != nil || !validName(in.FileName) || len(in.FileName) > 180 || in.SizeBytes < 1 || in.SizeBytes > maxCourseAssetBytes || !allowedAssetMIME(in.ContentType) {
		apiError(c, 400, "INVALID_ASSET", "Provide a supported PDF or image file no larger than 50 MB")
		return
	}
	var id string
	if err := h.DB.QueryRow(c.Request.Context(), `SELECT gen_random_uuid()::text`).Scan(&id); err != nil {
		apiError(c, 500, "ASSET_UPLOAD_FAILED", "Could not prepare file upload")
		return
	}
	key := "course-assets-staging/" + courseID + "/" + id + assetExtension(in.ContentType)
	_, err := h.DB.Exec(c.Request.Context(), `INSERT INTO course_assets(id,course_id,uploaded_by,storage_key,original_name,mime_type,size_bytes,status,expires_at) VALUES($1,$2,$3,$4,$5,$6,$7,'UPLOADING',now()+interval '15 minutes')`, id, courseID, p.UserID, key, filepath.Base(in.FileName), in.ContentType, in.SizeBytes)
	if err != nil {
		writeDBError(c, err, "ASSET_UPLOAD_FAILED")
		return
	}
	postURL, formFields, err := h.Storage.PresignPost(c.Request.Context(), key, in.ContentType, 10*time.Minute, maxCourseAssetBytes)
	if err != nil {
		_, _ = h.DB.Exec(c.Request.Context(), `UPDATE course_assets SET status='REJECTED',rejection_reason='could not create upload policy' WHERE id=$1`, id)
		apiError(c, 503, "ASSET_STORAGE_UNAVAILABLE", "Could not create a secure upload policy")
		return
	}
	c.JSON(201, gin.H{"assetId": id, "uploadUrl": postURL.String(), "method": "POST", "formFields": formFields, "expiresInSeconds": 600, "maxSizeBytes": maxCourseAssetBytes})
}

func (h *AssetHandler) CompleteUpload(c *gin.Context) {
	if h.Storage == nil {
		apiError(c, 503, "ASSET_STORAGE_UNAVAILABLE", "Course file storage is not configured")
		return
	}
	courseID, assetID := c.Param("courseID"), c.Param("assetID")
	if !uuidPattern.MatchString(courseID) || !uuidPattern.MatchString(assetID) {
		apiError(c, 400, "INVALID_ASSET", "Invalid course or asset identifier")
		return
	}
	p, _ := httpapi.PrincipalFrom(c)
	if !h.canEditCourse(c.Request.Context(), p.UserID, courseID) {
		apiError(c, 403, "FORBIDDEN", "You are not assigned to edit this course")
		return
	}
	var key, declaredMIME string
	var expectedSize int64
	err := h.DB.QueryRow(c.Request.Context(), `UPDATE course_assets SET status='VERIFYING' WHERE id=$1 AND course_id=$2 AND uploaded_by=$3 AND status='UPLOADING' AND expires_at>now() RETURNING storage_key,mime_type,size_bytes`, assetID, courseID, p.UserID).Scan(&key, &declaredMIME, &expectedSize)
	if err != nil {
		apiError(c, 404, "ASSET_UPLOAD_NOT_FOUND", "Upload is missing, expired, already being verified or already completed")
		return
	}
	info, err := h.Storage.Stat(c.Request.Context(), key)
	if err != nil || info.Size != expectedSize {
		h.rejectAsset(c.Request.Context(), assetID, key, "uploaded size did not match reservation")
		apiError(c, 400, "ASSET_SIZE_MISMATCH", "Uploaded file size did not match the reservation")
		return
	}
	data, err := h.Storage.Read(c.Request.Context(), key, maxCourseAssetBytes)
	if err != nil {
		h.rejectAsset(c.Request.Context(), assetID, key, "could not read uploaded object")
		apiError(c, 400, "ASSET_INVALID", "Uploaded file could not be verified")
		return
	}
	actualMIME := http.DetectContentType(data[:min(len(data), 512)])
	if !allowedAssetMIME(actualMIME) || !sameMIME(declaredMIME, actualMIME) {
		h.rejectAsset(c.Request.Context(), assetID, key, "file content did not match the declared supported type")
		apiError(c, 400, "ASSET_TYPE_MISMATCH", "File content does not match the declared supported type")
		return
	}
	if err = storage.ScanClamAV(c.Request.Context(), h.ClamAVAddress, data); err != nil {
		h.rejectAsset(c.Request.Context(), assetID, key, "malware scan failed or detected unsafe content")
		apiError(c, 422, "ASSET_SCAN_FAILED", "The file did not pass the malware scan")
		return
	}
	sum := sha256.Sum256(data)
	finalKey := strings.Replace(key, "course-assets-staging/", "course-assets/", 1)
	// Copy only if the staging object still has the ETag we scanned. The
	// browser's presigned POST may be reused until expiry, so lesson resources
	// reference a separate final key that the browser can never overwrite.
	if err = h.Storage.CopyVerified(c.Request.Context(), key, finalKey, info.ETag); err != nil {
		h.rejectAsset(c.Request.Context(), assetID, key, "staging object changed during verification")
		apiError(c, 409, "ASSET_CHANGED", "The uploaded file changed during verification; upload it again")
		return
	}
	tag, err := h.DB.Exec(c.Request.Context(), `UPDATE course_assets SET storage_key=$2,status='AVAILABLE',mime_type=$3,checksum_sha256=$4,scanned_at=now() WHERE id=$1 AND status='VERIFYING'`, assetID, finalKey, actualMIME, hex.EncodeToString(sum[:]))
	if err != nil || tag.RowsAffected() != 1 {
		_ = h.Storage.Remove(c.Request.Context(), finalKey)
		h.rejectAsset(c.Request.Context(), assetID, key, "database finalization failed")
		apiError(c, 500, "ASSET_FINALIZE_FAILED", "Could not finalize uploaded file")
		return
	}
	_ = h.Storage.Remove(c.Request.Context(), key)
	c.JSON(200, gin.H{"assetId": assetID, "status": "AVAILABLE", "mimeType": actualMIME, "sizeBytes": len(data)})
}

func (h *AssetHandler) AttachToLesson(c *gin.Context) {
	var in assetAttachInput
	if c.ShouldBindJSON(&in) != nil || !uuidPattern.MatchString(in.AssetID) || !validName(in.Title) {
		apiError(c, 400, "INVALID_RESOURCE", "Provide a valid asset and title")
		return
	}
	p, _ := httpapi.PrincipalFrom(c)
	lessonVersionID := c.Param("lessonVersionID")
	var assetID, courseID, storageKey, mimeType string
	var size int64
	err := h.DB.QueryRow(c.Request.Context(), `SELECT ca.id,co.id,ca.storage_key,ca.mime_type,ca.size_bytes FROM course_assets ca JOIN courses co ON co.id=ca.course_id JOIN lesson_versions lv ON lv.id=$2 JOIN lessons l ON l.id=lv.lesson_id JOIN course_modules m ON m.id=l.module_id JOIN course_versions cv ON cv.id=m.course_version_id WHERE ca.id=$1 AND ca.status='AVAILABLE' AND cv.course_id=co.id AND co.status IN ('DRAFT','CHANGES_REQUESTED') AND ((EXISTS(SELECT 1 FROM course_staff cs WHERE cs.course_id=co.id AND cs.user_id=$3 AND cs.assignment_role IN ('AUTHOR','MANAGER')) AND EXISTS(SELECT 1 FROM user_roles ur JOIN role_permissions rp ON rp.role_id=ur.role_id JOIN permissions pm ON pm.id=rp.permission_id WHERE ur.user_id=$3 AND pm.code='courses.edit_assigned')) OR EXISTS(SELECT 1 FROM user_roles ur JOIN roles r ON r.id=ur.role_id WHERE ur.user_id=$3 AND r.code IN ('ADMIN','SUPER_ADMIN')))`, in.AssetID, lessonVersionID, p.UserID).Scan(&assetID, &courseID, &storageKey, &mimeType, &size)
	if err != nil {
		apiError(c, 403, "FORBIDDEN", "Asset or lesson version is not available to this account")
		return
	}
	var id string
	err = h.DB.QueryRow(c.Request.Context(), `INSERT INTO lesson_resources(lesson_version_id,resource_type,title,storage_key,mime_type,size_bytes,asset_id) VALUES($1,'FILE',$2,$3,$4,$5,$6) RETURNING id`, lessonVersionID, strings.TrimSpace(in.Title), storageKey, mimeType, size, assetID).Scan(&id)
	if err != nil {
		writeDBError(c, err, "RESOURCE_CREATE_FAILED")
		return
	}
	c.JSON(201, gin.H{"id": id, "assetId": assetID, "type": "FILE"})
}

func (h *AssetHandler) DownloadURL(c *gin.Context) {
	if h.Storage == nil {
		apiError(c, 503, "ASSET_STORAGE_UNAVAILABLE", "Course file storage is not configured")
		return
	}
	assetID := c.Param("assetID")
	if !uuidPattern.MatchString(assetID) {
		apiError(c, 400, "INVALID_ASSET", "Invalid asset identifier")
		return
	}
	p, _ := httpapi.PrincipalFrom(c)
	var key, courseID string
	err := h.DB.QueryRow(c.Request.Context(), `SELECT ca.storage_key,ca.course_id FROM course_assets ca WHERE ca.id=$1 AND ca.status='AVAILABLE' AND (EXISTS(SELECT 1 FROM course_staff cs WHERE cs.course_id=ca.course_id AND cs.user_id=$2) OR EXISTS(SELECT 1 FROM user_roles ur JOIN roles r ON r.id=ur.role_id WHERE ur.user_id=$2 AND r.code IN ('ADMIN','SUPER_ADMIN')))`, assetID, p.UserID).Scan(&key, &courseID)
	if err != nil {
		apiError(c, 404, "ASSET_NOT_FOUND", "Asset not found or access denied")
		return
	}
	getURL, err := h.Storage.PresignGet(c.Request.Context(), key, 5*time.Minute)
	if err != nil {
		apiError(c, 503, "ASSET_STORAGE_UNAVAILABLE", "Could not create a secure download URL")
		return
	}
	c.JSON(200, gin.H{"downloadUrl": getURL.String(), "expiresInSeconds": 300})
}

// LearnerDownloadURL issues a short-lived download URL for an AVAILABLE asset
// only when the caller has an active free entitlement for the course.
func (h *AssetHandler) LearnerDownloadURL(c *gin.Context) {
	if h.Storage == nil {
		apiError(c, 503, "ASSET_STORAGE_UNAVAILABLE", "Course file storage is not configured")
		return
	}
	assetID := c.Param("assetID")
	if !uuidPattern.MatchString(assetID) {
		apiError(c, 400, "INVALID_ASSET", "Invalid asset identifier")
		return
	}
	p, ok := httpapi.PrincipalFrom(c)
	if !ok {
		apiError(c, 401, "UNAUTHENTICATED", "Authentication required")
		return
	}
	var key, courseID string
	err := h.DB.QueryRow(c.Request.Context(), `
		SELECT ca.storage_key, ca.course_id
		FROM course_assets ca
		JOIN enrollments e ON e.course_id = ca.course_id AND e.user_id = $2
		JOIN course_entitlements ce ON ce.enrollment_id = e.id AND ce.revoked_at IS NULL
		WHERE ca.id = $1 AND ca.status = 'AVAILABLE'
		  AND e.status IN ('ACTIVE','COMPLETED')`, assetID, p.UserID).Scan(&key, &courseID)
	if err != nil {
		apiError(c, 404, "ASSET_NOT_FOUND", "Asset not found or access denied")
		return
	}
	getURL, err := h.Storage.PresignGet(c.Request.Context(), key, 5*time.Minute)
	if err != nil {
		apiError(c, 503, "ASSET_STORAGE_UNAVAILABLE", "Could not create a secure download URL")
		return
	}
	c.JSON(200, gin.H{"downloadUrl": getURL.String(), "expiresInSeconds": 300})
}

func (h *AssetHandler) canEditCourse(ctx context.Context, userID, courseID string) bool {
	var allowed bool
	err := h.DB.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM courses co WHERE co.id=$2 AND co.status IN ('DRAFT','CHANGES_REQUESTED') AND (EXISTS(SELECT 1 FROM user_roles ur JOIN roles r ON r.id=ur.role_id WHERE ur.user_id=$1 AND r.code IN ('ADMIN','SUPER_ADMIN')) OR EXISTS(SELECT 1 FROM course_staff cs WHERE cs.course_id=co.id AND cs.user_id=$1 AND cs.assignment_role IN ('AUTHOR','MANAGER') AND EXISTS(SELECT 1 FROM user_roles ur JOIN role_permissions rp ON rp.role_id=ur.role_id JOIN permissions pm ON pm.id=rp.permission_id WHERE ur.user_id=$1 AND pm.code='courses.edit_assigned'))))`, userID, courseID).Scan(&allowed)
	return err == nil && allowed
}
func (h *AssetHandler) rejectAsset(ctx context.Context, id, key, reason string) {
	_, _ = h.DB.Exec(ctx, `UPDATE course_assets SET status='REJECTED',rejection_reason=$2,scanned_at=now() WHERE id=$1 AND status IN ('UPLOADING','VERIFYING')`, id, reason)
	if h.Storage != nil {
		_ = h.Storage.Remove(ctx, key)
	}
}
func assetExtension(mimeType string) string {
	switch strings.ToLower(strings.TrimSpace(strings.Split(mimeType, ";")[0])) {
	case "application/pdf":
		return ".pdf"
	case "image/jpeg":
		return ".jpg"
	case "image/png":
		return ".png"
	case "image/webp":
		return ".webp"
	default:
		return ".bin"
	}
}

func allowedAssetMIME(value string) bool {
	value = strings.ToLower(strings.TrimSpace(strings.Split(value, ";")[0]))
	switch value {
	case "application/pdf", "image/jpeg", "image/png", "image/webp":
		return true
	default:
		return false
	}
}
func sameMIME(declared, actual string) bool {
	return strings.EqualFold(strings.TrimSpace(strings.Split(declared, ";")[0]), actual)
}
