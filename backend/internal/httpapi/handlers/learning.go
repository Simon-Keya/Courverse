package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/courverse/courverse-api/internal/httpapi"
	"github.com/courverse/courverse-api/internal/learning"
	"github.com/gin-gonic/gin"
)

type LearningHandler struct {
	Repo *learning.Repository
}

func (h *LearningHandler) Enroll(c *gin.Context) {
	p, ok := httpapi.PrincipalFrom(c)
	if !ok {
		apiError(c, 401, "UNAUTHENTICATED", "Authentication required")
		return
	}
	courseID := c.Param("courseID")
	if !uuidPattern.MatchString(courseID) {
		apiError(c, 400, "INVALID_COURSE", "Invalid course identifier")
		return
	}
	enr, err := h.Repo.Enroll(c.Request.Context(), p.UserID, courseID)
	if errors.Is(err, learning.ErrNotFound) {
		apiError(c, 404, "COURSE_NOT_FOUND", "Published free course not found")
		return
	}
	if errors.Is(err, learning.ErrAlreadyExists) {
		apiError(c, 409, "ALREADY_ENROLLED", "You are already enrolled in this course")
		return
	}
	if errors.Is(err, learning.ErrNotEligible) {
		apiError(c, 403, "NOT_ELIGIBLE", "This course is not available for free enrolment")
		return
	}
	if err != nil {
		writeDBError(c, err, "ENROLL_FAILED")
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"enrollmentId":    enr.ID,
		"courseId":        enr.CourseID,
		"courseVersionId": enr.CourseVersionID,
		"status":          enr.Status,
		"title":           enr.CourseTitle,
		"slug":            enr.CourseSlug,
	})
}

func (h *LearningHandler) MyLearning(c *gin.Context) {
	p, ok := httpapi.PrincipalFrom(c)
	if !ok {
		apiError(c, 401, "UNAUTHENTICATED", "Authentication required")
		return
	}
	list, err := h.Repo.ListMyEnrollments(c.Request.Context(), p.UserID)
	if err != nil {
		writeDBError(c, err, "LIST_FAILED")
		return
	}
	items := make([]gin.H, 0, len(list))
	for _, e := range list {
		items = append(items, gin.H{
			"enrollmentId":    e.ID,
			"courseId":        e.CourseID,
			"courseVersionId": e.CourseVersionID,
			"status":          e.Status,
			"title":           e.CourseTitle,
			"slug":            e.CourseSlug,
			"enrolledAt":      e.EnrolledAt,
			"lastAccessedAt":  e.LastAccessedAt,
			"progressPercent": e.ProgressPercent,
		})
	}
	c.JSON(http.StatusOK, gin.H{"enrollments": items})
}

func (h *LearningHandler) CourseOutline(c *gin.Context) {
	p, ok := httpapi.PrincipalFrom(c)
	if !ok {
		apiError(c, 401, "UNAUTHENTICATED", "Authentication required")
		return
	}
	courseID := c.Param("courseID")
	if !uuidPattern.MatchString(courseID) {
		apiError(c, 400, "INVALID_COURSE", "Invalid course identifier")
		return
	}
	outline, err := h.Repo.GetCourseOutline(c.Request.Context(), p.UserID, courseID)
	if errors.Is(err, learning.ErrNotFound) {
		apiError(c, 404, "NOT_ENROLLED", "You are not enrolled in this course")
		return
	}
	if errors.Is(err, learning.ErrForbidden) {
		apiError(c, 403, "FORBIDDEN", "No active entitlement for this course")
		return
	}
	if err != nil {
		writeDBError(c, err, "OUTLINE_FAILED")
		return
	}
	modules := make([]gin.H, 0, len(outline.Modules))
	for _, m := range outline.Modules {
		lessons := make([]gin.H, 0, len(m.Lessons))
		for _, l := range m.Lessons {
			lessons = append(lessons, gin.H{
				"id": l.ID, "slug": l.Slug, "title": l.Title, "type": l.LessonType,
				"sortOrder": l.SortOrder, "isRequired": l.IsRequired,
				"estimatedMinutes": l.EstimatedMinutes, "progressStatus": l.ProgressStatus,
				"completedAt": l.CompletedAt,
			})
		}
		modules = append(modules, gin.H{
			"id": m.ID, "title": m.Title, "sortOrder": m.SortOrder,
			"isRequired": m.IsRequired, "lessons": lessons,
		})
	}
	c.JSON(http.StatusOK, gin.H{
		"courseId": outline.CourseID, "courseVersionId": outline.CourseVersionID,
		"title": outline.Title, "slug": outline.Slug, "status": outline.Status,
		"enrollmentId": outline.EnrollmentID, "progressPercent": outline.ProgressPercent,
		"completed": outline.Completed, "modules": modules,
	})
}

func (h *LearningHandler) GetLesson(c *gin.Context) {
	p, ok := httpapi.PrincipalFrom(c)
	if !ok {
		apiError(c, 401, "UNAUTHENTICATED", "Authentication required")
		return
	}
	courseID, lessonID := c.Param("courseID"), c.Param("lessonID")
	if !uuidPattern.MatchString(courseID) || !uuidPattern.MatchString(lessonID) {
		apiError(c, 400, "INVALID_ID", "Invalid course or lesson identifier")
		return
	}
	detail, err := h.Repo.GetLessonForLearner(c.Request.Context(), p.UserID, courseID, lessonID)
	if errors.Is(err, learning.ErrNotFound) {
		apiError(c, 404, "LESSON_NOT_FOUND", "Lesson not found or not part of an enrolled published course")
		return
	}
	if errors.Is(err, learning.ErrForbidden) {
		apiError(c, 403, "FORBIDDEN", "No active entitlement for this course")
		return
	}
	if err != nil {
		writeDBError(c, err, "LESSON_FAILED")
		return
	}
	resources := make([]gin.H, 0, len(detail.Resources))
	for _, r := range detail.Resources {
		resources = append(resources, gin.H{
			"id": r.ID, "type": r.Type, "title": r.Title, "mimeType": r.MimeType,
			"sizeBytes": r.SizeBytes, "externalUrl": r.ExternalURL, "assetId": r.AssetID,
		})
	}
	c.JSON(http.StatusOK, gin.H{
		"id": detail.ID, "moduleId": detail.ModuleID, "versionId": detail.VersionID,
		"title": detail.Title, "summary": detail.Summary, "type": detail.LessonType,
		"content": detail.Content, "estimatedMinutes": detail.EstimatedMinutes,
		"isRequired": detail.IsRequired, "progressStatus": detail.ProgressStatus,
		"resources": resources, "prevLessonId": detail.PrevLessonID, "nextLessonId": detail.NextLessonID,
	})
}

func (h *LearningHandler) CompleteLesson(c *gin.Context) {
	p, ok := httpapi.PrincipalFrom(c)
	if !ok {
		apiError(c, 401, "UNAUTHENTICATED", "Authentication required")
		return
	}
	courseID, lessonID := c.Param("courseID"), c.Param("lessonID")
	if !uuidPattern.MatchString(courseID) || !uuidPattern.MatchString(lessonID) {
		apiError(c, 400, "INVALID_ID", "Invalid course or lesson identifier")
		return
	}
	err := h.Repo.MarkLessonComplete(c.Request.Context(), p.UserID, courseID, lessonID)
	if errors.Is(err, learning.ErrNotFound) {
		apiError(c, 404, "LESSON_NOT_FOUND", "Lesson not found")
		return
	}
	if errors.Is(err, learning.ErrForbidden) {
		apiError(c, 403, "FORBIDDEN", "No active entitlement for this course")
		return
	}
	if err != nil {
		writeDBError(c, err, "COMPLETE_FAILED")
		return
	}
	// Attempt course completion after each required lesson.
	completed, _ := h.Repo.TryCompleteCourse(c.Request.Context(), p.UserID, courseID)
	c.JSON(http.StatusOK, gin.H{"lessonId": lessonID, "status": "COMPLETED", "courseCompleted": completed})
}

func (h *LearningHandler) Withdraw(c *gin.Context) {
	p, ok := httpapi.PrincipalFrom(c)
	if !ok {
		apiError(c, 401, "UNAUTHENTICATED", "Authentication required")
		return
	}
	courseID := c.Param("courseID")
	if !uuidPattern.MatchString(courseID) {
		apiError(c, 400, "INVALID_COURSE", "Invalid course identifier")
		return
	}
	err := h.Repo.Withdraw(c.Request.Context(), p.UserID, courseID)
	if errors.Is(err, learning.ErrNotFound) {
		apiError(c, 404, "NOT_ENROLLED", "No active enrolment to withdraw")
		return
	}
	if err != nil {
		writeDBError(c, err, "WITHDRAW_FAILED")
		return
	}
	c.JSON(http.StatusOK, gin.H{"courseId": courseID, "status": "DROPPED"})
}

func (h *LearningHandler) ListAssessments(c *gin.Context) {
	p, ok := httpapi.PrincipalFrom(c)
	if !ok {
		apiError(c, 401, "UNAUTHENTICATED", "Authentication required")
		return
	}
	courseID := c.Param("courseID")
	if !uuidPattern.MatchString(courseID) {
		apiError(c, 400, "INVALID_COURSE", "Invalid course identifier")
		return
	}
	list, err := h.Repo.ListCourseAssessments(c.Request.Context(), p.UserID, courseID)
	if errors.Is(err, learning.ErrForbidden) {
		apiError(c, 403, "FORBIDDEN", "No active entitlement for this course")
		return
	}
	if err != nil {
		writeDBError(c, err, "ASSESSMENTS_FAILED")
		return
	}
	items := make([]gin.H, 0, len(list))
	for _, a := range list {
		items = append(items, gin.H{
			"id": a.ID, "code": a.Code, "title": a.Title, "versionId": a.VersionID,
			"isRequired": a.IsRequired, "passingScorePercent": a.PassingScorePercent,
			"maxAttempts": a.MaxAttempts, "timeLimitSeconds": a.TimeLimitSeconds,
			"attemptCount": a.AttemptCount, "bestScorePercent": a.BestScorePercent, "passed": a.Passed,
		})
	}
	c.JSON(http.StatusOK, gin.H{"assessments": items})
}

func (h *LearningHandler) StartAttempt(c *gin.Context) {
	p, ok := httpapi.PrincipalFrom(c)
	if !ok {
		apiError(c, 401, "UNAUTHENTICATED", "Authentication required")
		return
	}
	courseID, assessmentID := c.Param("courseID"), c.Param("assessmentID")
	if !uuidPattern.MatchString(courseID) || !uuidPattern.MatchString(assessmentID) {
		apiError(c, 400, "INVALID_ID", "Invalid course or assessment identifier")
		return
	}
	var in struct {
		IdempotencyKey string `json:"idempotencyKey"`
	}
	_ = c.ShouldBindJSON(&in)
	attempt, err := h.Repo.StartAttempt(c.Request.Context(), p.UserID, courseID, assessmentID, in.IdempotencyKey)
	if errors.Is(err, learning.ErrNotFound) {
		apiError(c, 404, "ASSESSMENT_NOT_FOUND", "Assessment not found for this enrolment")
		return
	}
	if errors.Is(err, learning.ErrForbidden) {
		apiError(c, 403, "FORBIDDEN", "No active entitlement for this course")
		return
	}
	if errors.Is(err, learning.ErrNotEligible) {
		apiError(c, 403, "ATTEMPT_LIMIT", "Maximum attempts reached for this assessment")
		return
	}
	if err != nil {
		writeDBError(c, err, "START_ATTEMPT_FAILED")
		return
	}
	questions := make([]gin.H, 0, len(attempt.Questions))
	for _, q := range attempt.Questions {
		opts := make([]gin.H, 0, len(q.Options))
		for _, o := range q.Options {
			opts = append(opts, gin.H{"id": o.ID, "body": o.Body, "sortOrder": o.SortOrder})
		}
		questions = append(questions, gin.H{
			"id": q.ID, "type": q.Type, "prompt": q.Prompt, "points": q.Points,
			"sortOrder": q.SortOrder, "options": opts,
		})
	}
	c.JSON(http.StatusCreated, gin.H{
		"attemptId": attempt.ID, "status": attempt.Status, "attemptNumber": attempt.AttemptNumber,
		"startedAt": attempt.StartedAt, "questions": questions,
	})
}

func (h *LearningHandler) SubmitAttempt(c *gin.Context) {
	p, ok := httpapi.PrincipalFrom(c)
	if !ok {
		apiError(c, 401, "UNAUTHENTICATED", "Authentication required")
		return
	}
	attemptID := c.Param("attemptID")
	if !uuidPattern.MatchString(attemptID) {
		apiError(c, 400, "INVALID_ID", "Invalid attempt identifier")
		return
	}
	var in struct {
		Answers map[string]json.RawMessage `json:"answers"`
	}
	if c.ShouldBindJSON(&in) != nil || in.Answers == nil {
		apiError(c, 400, "INVALID_ANSWERS", "Provide answers as a map of questionId to response")
		return
	}
	result, err := h.Repo.SubmitAttempt(c.Request.Context(), p.UserID, attemptID, in.Answers)
	if errors.Is(err, learning.ErrNotFound) {
		apiError(c, 404, "ATTEMPT_NOT_FOUND", "Attempt not found")
		return
	}
	if errors.Is(err, learning.ErrForbidden) {
		apiError(c, 403, "FORBIDDEN", "You do not own this attempt")
		return
	}
	if errors.Is(err, learning.ErrConflict) {
		apiError(c, 409, "ALREADY_SUBMITTED", "This attempt is no longer in progress")
		return
	}
	if errors.Is(err, learning.ErrNotEligible) {
		apiError(c, 403, "TIME_EXPIRED", "The time limit for this attempt has expired")
		return
	}
	if err != nil {
		writeDBError(c, err, "SUBMIT_FAILED")
		return
	}
	results := make([]gin.H, 0, len(result.Results))
	for _, r := range result.Results {
		item := gin.H{"questionId": r.QuestionID, "response": r.Response, "awardedPoints": r.AwardedPoints, "correct": r.Correct}
		if result.ShowAnswers && len(r.Explanation) > 0 && string(r.Explanation) != "null" {
			item["explanation"] = r.Explanation
		}
		results = append(results, item)
	}
	c.JSON(http.StatusOK, gin.H{
		"attemptId": result.ID, "status": result.Status,
		"scorePercent": result.ScorePercent, "passed": result.Passed,
		"showAnswers": result.ShowAnswers, "results": results,
	})
}
