package app

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/courverse/courverse-api/internal/admin"
	"github.com/courverse/courverse-api/internal/certificates"
	"github.com/courverse/courverse-api/internal/config"
	"github.com/courverse/courverse-api/internal/database"
	"github.com/courverse/courverse-api/internal/httpapi/handlers"
	"github.com/courverse/courverse-api/internal/httpapi/middleware"
	"github.com/courverse/courverse-api/internal/identity"
	"github.com/courverse/courverse-api/internal/learning"
	"github.com/courverse/courverse-api/internal/storage"
	"github.com/gin-gonic/gin"
)

func Router(cfg config.Config, db *database.Handle) *gin.Engine {
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	// Trust forwarding headers only for explicitly configured proxy CIDRs.
	// An empty list disables forwarded-header trust and uses the socket peer IP.
	if err := r.SetTrustedProxies(cfg.TrustedProxyCIDRs); err != nil {
		panic("invalid TRUSTED_PROXY_CIDRS after configuration validation: " + err.Error())
	}
	r.Use(gin.Recovery(), middleware.RequestID(), middleware.SecurityHeaders(cfg), middleware.AccessLog(slog.Default()), middleware.CORS(cfg), middleware.CSRF(cfg), middleware.MaxBodySize(1<<20))
	r.GET("/health/live", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok", "service": cfg.Name}) })
	r.GET("/health/ready", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		if e := db.Pool.Ping(ctx); e != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "not_ready"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ready", "database": "ok"})
	})
	api := r.Group(cfg.APIPrefix)
	repo := identity.NewRepository(db.Pool)
	service := &identity.Service{Repo: repo, Config: cfg}
	auth := &handlers.AuthHandler{Service: service, Config: cfg}
	catalog := &handlers.CatalogHandler{DB: db.Pool, Identity: repo}
	var assetStore *storage.S3
	if cfg.StorageEndpoint != "" {
		var storageErr error
		assetStore, storageErr = storage.NewS3(cfg.StorageEndpoint, cfg.StoragePublicEndpoint, cfg.StorageBucket, cfg.StorageAccessKey, cfg.StorageSecretKey, cfg.StorageRegion, cfg.StorageUseSSL)
		if storageErr != nil {
			slog.Error("course asset storage unavailable", "error", storageErr)
		}
	}
	assets := &handlers.AssetHandler{DB: db.Pool, Storage: assetStore, ClamAVAddress: cfg.ClamAVAddress}
	adminRepo := &admin.Repository{DB: db.Pool}
	adminHandlers := &handlers.AdminHandler{Repo: adminRepo, Identity: repo}
	certRepo := &certificates.Repository{DB: db.Pool}
	stripeClient := certificates.NewStripeClient(cfg.StripeSecretKey, cfg.StripeWebhookSecret, cfg.StripeSuccessURL, cfg.StripeCancelURL)
	paystackClient := certificates.NewPaystackClient(cfg.PaystackSecretKey, cfg.PaystackWebhookSecret, cfg.PaystackRedirectURL)
	certs := &handlers.CertificateHandler{Repo: certRepo, Stripe: stripeClient, Paystack: paystackClient, Config: cfg}
	api.GET("/categories", catalog.Categories)
	api.GET("/categories/slug/:slug", catalog.CategoryBySlug)
	api.GET("/courses", catalog.ListCourses)
	api.GET("/courses/:courseKey", catalog.PublicCourse)
	api.GET("/certificates/verify/:credentialId", certs.Verify)
	api.GET("/certificates/:credentialId/pdf", certs.DownloadPDF)
	api.POST("/payments/stripe/webhook", certs.StripeWebhook)
	api.POST("/payments/paystack/webhook", certs.PaystackWebhook)
	// Sensitive unauthenticated endpoints receive conservative per-IP limits.
	// These in-process limits complement (not replace) distributed edge limits.
	api.POST("/auth/register", middleware.RateLimit(5, time.Minute), auth.Register)
	api.POST("/auth/signup", middleware.RateLimit(5, time.Minute), auth.Register)
	api.POST("/auth/login", middleware.RateLimit(10, time.Minute), auth.Login)
	api.POST("/auth/refresh", middleware.RateLimit(30, time.Minute), auth.Refresh)
	api.POST("/auth/logout", middleware.RateLimit(20, time.Minute), auth.Logout)
	api.POST("/auth/verify-email", middleware.RateLimit(10, time.Minute), auth.VerifyEmail)
	api.POST("/auth/forgot-password", middleware.RateLimit(5, time.Minute), auth.ForgotPassword)
	api.POST("/auth/reset-password", middleware.RateLimit(5, time.Minute), auth.ResetPassword)
	protected := api.Group("")
	protected.Use(middleware.Authenticate(cfg, repo))
	protected.GET("/auth/me", auth.Me)
	protected.POST("/auth/logout-all", auth.LogoutAll)
	protected.GET("/auth/profile", auth.Me)

	learnRepo := &learning.Repository{DB: db.Pool}
	learn := &handlers.LearningHandler{Repo: learnRepo}
	protected.GET("/my-learning", learn.MyLearning)
	protected.POST("/courses/:courseID/enroll", learn.Enroll)
	protected.DELETE("/courses/:courseID/enrollment", learn.Withdraw)
	protected.GET("/courses/:courseID/learn", learn.CourseOutline)
	protected.GET("/courses/:courseID/lessons/:lessonID", learn.GetLesson)
	protected.POST("/courses/:courseID/lessons/:lessonID/complete", learn.CompleteLesson)
	protected.GET("/courses/:courseID/assessments", learn.ListAssessments)
	protected.POST("/courses/:courseID/assessments/:assessmentID/attempts", learn.StartAttempt)
	protected.POST("/assessment-attempts/:attemptID/submit", learn.SubmitAttempt)
	protected.GET("/learner/assets/:assetID/download-url", assets.LearnerDownloadURL)
	protected.GET("/certificates/mine", certs.Mine)
	protected.GET("/payments/paystack/:reference/status", certs.PaystackPaymentStatus)
	protected.GET("/payments/methods", certs.PaymentMethods)
	protected.PATCH("/auth/payment-country", certs.UpdatePaymentCountry)
	protected.GET("/courses/:courseID/certificate/eligibility", certs.Eligibility)
	protected.POST("/courses/:courseID/certificate", certs.IssueOrCheckout)

	staff := protected.Group("/staff")
	staff.GET("/users", middleware.RequirePermission(repo, "users.read"), adminHandlers.Users)
	staff.PATCH("/users/:userID/status", middleware.RequirePermission(repo, "users.manage"), adminHandlers.UpdateUserStatus)
	staff.PUT("/users/:userID/roles", middleware.RequirePermission(repo, "roles.manage"), adminHandlers.ReplaceUserRoles)
	staff.GET("/roles", middleware.RequirePermission(repo, "roles.manage"), adminHandlers.Roles)
	staff.GET("/reports/overview", middleware.RequirePermission(repo, "reports.read"), adminHandlers.Overview)
	staff.GET("/audit-logs", middleware.RequirePermission(repo, "audit.read"), adminHandlers.AuditLogs)
	staff.GET("/payments", middleware.RequirePermission(repo, "payments.read"), adminHandlers.Payments)
	staff.GET("/contributors", middleware.RequirePermission(repo, "reports.read"), adminHandlers.Contributors)
	staff.GET("/rewards", middleware.RequirePermission(repo, "reports.read"), adminHandlers.Rewards)
	staff.GET("/courses", catalog.StaffCourses)
	staff.POST("/certificates/:credentialId/revoke", middleware.RequirePermission(repo, "certificates.manage"), certs.Revoke)
	staff.POST("/certificates/:credentialId/reissue", middleware.RequirePermission(repo, "certificates.manage"), certs.Reissue)
	staff.POST("/courses", middleware.RequirePermission(repo, "courses.create"), catalog.CreateCourse)
	staff.GET("/courses/:courseID", catalog.CourseDetail)
	staff.PATCH("/courses/:courseID", catalog.UpdateCourse)
	staff.POST("/courses/:courseID/versions", catalog.CreateDraftVersion)
	staff.POST("/courses/:courseID/modules", catalog.CreateModule)
	staff.PATCH("/modules/:moduleID", catalog.UpdateModule)
	staff.POST("/modules/:moduleID/lessons", catalog.CreateLesson)
	staff.PATCH("/lessons/:lessonID", catalog.UpdateLesson)
	staff.POST("/lesson-versions/:lessonVersionID/resources", catalog.AddLessonLink)
	staff.POST("/courses/:courseID/submit", catalog.SubmitForReview)
	staff.GET("/review-queue", middleware.RequirePermission(repo, "courses.review"), catalog.ReviewQueue)
	staff.POST("/courses/:courseID/request-changes", middleware.RequirePermission(repo, "courses.review"), catalog.RequestChanges)
	staff.POST("/courses/:courseID/approve", middleware.RequirePermission(repo, "courses.review"), catalog.ApproveCourse)
	staff.POST("/courses/:courseID/publish", middleware.RequirePermission(repo, "courses.publish"), catalog.PublishCourse)
	staff.POST("/courses/:courseID/archive", middleware.RequirePermission(repo, "courses.manage_all"), catalog.ArchiveCourse)
	staff.POST("/courses/:courseID/staff", middleware.RequirePermission(repo, "courses.assign_staff"), catalog.AssignStaff)
	staff.POST("/courses/:courseID/assets/upload-url", assets.UploadURL)
	staff.POST("/courses/:courseID/assets/:assetID/complete", assets.CompleteUpload)
	staff.GET("/assets/:assetID/download-url", assets.DownloadURL)
	staff.POST("/lesson-versions/:lessonVersionID/assets", assets.AttachToLesson)
	staff.GET("/assignable-users", middleware.RequirePermission(repo, "courses.assign_staff"), catalog.AssignableStaff)
	staff.GET("/courses/:courseID/staff", middleware.RequirePermission(repo, "courses.assign_staff"), catalog.CourseStaff)
	staff.DELETE("/courses/:courseID/staff/:userID/:role", middleware.RequirePermission(repo, "courses.assign_staff"), catalog.RemoveStaff)
	staff.POST("/categories", middleware.RequirePermission(repo, "categories.manage"), catalog.CreateCategory)
	staff.PATCH("/categories/:categoryID", middleware.RequirePermission(repo, "categories.manage"), catalog.UpdateCategory)
	return r
}
