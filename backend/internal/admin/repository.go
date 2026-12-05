package admin

import (
	"context"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct{ DB *pgxpool.Pool }

type User struct {
	ID              string     `json:"id"`
	Email           string     `json:"email"`
	Username        *string    `json:"username"`
	FirstName       *string    `json:"firstName"`
	LastName        *string    `json:"lastName"`
	Status          string     `json:"status"`
	EmailVerifiedAt *time.Time `json:"emailVerifiedAt"`
	CreatedAt       time.Time  `json:"createdAt"`
	Roles           []string   `json:"roles"`
}
type UserPage struct {
	Items []User `json:"items"`
	Page  int    `json:"page"`
	Limit int    `json:"limit"`
	Total int64  `json:"total"`
}

func pageBounds(page, limit int) (int, int) {
	if page < 1 {
		page = 1
	}
	if page > 1_000_000 {
		page = 1_000_000
	}
	if limit < 1 {
		limit = 25
	}
	if limit > 100 {
		limit = 100
	}
	return page, limit
}

func (r *Repository) ListUsers(ctx context.Context, page, limit int, search, status string) (UserPage, error) {
	page, limit = pageBounds(page, limit)
	search = strings.TrimSpace(search)
	filter := "%" + search + "%"
	var total int64
	err := r.DB.QueryRow(ctx, `SELECT count(*) FROM users u WHERE ($1='' OR u.email ILIKE $2 OR COALESCE(u.first_name,'') ILIKE $2 OR COALESCE(u.last_name,'') ILIKE $2 OR COALESCE(u.username,'') ILIKE $2) AND ($3='' OR u.status=$3)`, search, filter, status).Scan(&total)
	if err != nil {
		return UserPage{}, err
	}
	rows, err := r.DB.Query(ctx, `SELECT u.id,u.email,u.username,u.first_name,u.last_name,u.status,u.email_verified_at,u.created_at,COALESCE(array_agg(DISTINCT r.code) FILTER (WHERE r.code IS NOT NULL),'{}') FROM users u LEFT JOIN user_roles ur ON ur.user_id=u.id LEFT JOIN roles r ON r.id=ur.role_id WHERE ($1='' OR u.email ILIKE $2 OR COALESCE(u.first_name,'') ILIKE $2 OR COALESCE(u.last_name,'') ILIKE $2 OR COALESCE(u.username,'') ILIKE $2) AND ($3='' OR u.status=$3) GROUP BY u.id ORDER BY u.created_at DESC LIMIT $4 OFFSET $5`, search, filter, status, limit, (page-1)*limit)
	if err != nil {
		return UserPage{}, err
	}
	defer rows.Close()
	items := make([]User, 0)
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Email, &u.Username, &u.FirstName, &u.LastName, &u.Status, &u.EmailVerifiedAt, &u.CreatedAt, &u.Roles); err != nil {
			return UserPage{}, err
		}
		items = append(items, u)
	}
	if err := rows.Err(); err != nil {
		return UserPage{}, err
	}
	return UserPage{Items: items, Page: page, Limit: limit, Total: total}, nil
}

type Role struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	IsSystem bool   `json:"isSystem"`
}

func (r *Repository) ListRoles(ctx context.Context) ([]Role, error) {
	rows, err := r.DB.Query(ctx, `SELECT code,name,is_system FROM roles ORDER BY CASE code WHEN 'SUPER_ADMIN' THEN 1 WHEN 'ADMIN' THEN 2 WHEN 'COURSE_REVIEWER' THEN 3 WHEN 'COURSE_AUTHOR' THEN 4 WHEN 'SUPPORT' THEN 5 ELSE 6 END, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Role, 0)
	for rows.Next() {
		var v Role
		if err := rows.Scan(&v.Code, &v.Name, &v.IsSystem); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

type Overview struct {
	TotalUsers        int64 `json:"totalUsers"`
	ActiveUsers       int64 `json:"activeUsers"`
	TotalCourses      int64 `json:"totalCourses"`
	PublishedCourses  int64 `json:"publishedCourses"`
	PendingReview     int64 `json:"pendingReview"`
	ActiveEnrollments int64 `json:"activeEnrollments"`
	ValidCertificates int64 `json:"validCertificates"`
	TotalPayments     int64 `json:"totalPayments"`
	PendingPayments   int64 `json:"pendingPayments"`
}

func (r *Repository) Overview(ctx context.Context) (Overview, error) {
	var o Overview
	err := r.DB.QueryRow(ctx, `SELECT (SELECT count(*) FROM users),(SELECT count(*) FROM users WHERE status='ACTIVE'),(SELECT count(*) FROM courses),(SELECT count(*) FROM courses WHERE status='PUBLISHED'),(SELECT count(*) FROM courses WHERE status='IN_REVIEW'),(SELECT count(*) FROM enrollments WHERE status='ACTIVE'),(SELECT count(*) FROM certificates WHERE status='VALID'),(SELECT count(*) FROM payments),(SELECT count(*) FROM payments WHERE status IN ('CREATED','PENDING'))`).Scan(&o.TotalUsers, &o.ActiveUsers, &o.TotalCourses, &o.PublishedCourses, &o.PendingReview, &o.ActiveEnrollments, &o.ValidCertificates, &o.TotalPayments, &o.PendingPayments)
	return o, err
}

type AuditEntry struct {
	ID           string    `json:"id"`
	ActorEmail   *string   `json:"actorEmail"`
	Action       string    `json:"action"`
	ResourceType string    `json:"resourceType"`
	ResourceID   *string   `json:"resourceId"`
	Reason       *string   `json:"reason"`
	CreatedAt    time.Time `json:"createdAt"`
}
type AuditPage struct {
	Items []AuditEntry `json:"items"`
	Page  int          `json:"page"`
	Limit int          `json:"limit"`
	Total int64        `json:"total"`
}

func (r *Repository) AuditLogs(ctx context.Context, page, limit int, action, resourceType string) (AuditPage, error) {
	page, limit = pageBounds(page, limit)
	action = strings.TrimSpace(action)
	resourceType = strings.TrimSpace(resourceType)
	var total int64
	if err := r.DB.QueryRow(ctx, `SELECT count(*) FROM audit_logs WHERE ($1='' OR action ILIKE '%'||$1||'%') AND ($2='' OR resource_type=$2)`, action, resourceType).Scan(&total); err != nil {
		return AuditPage{}, err
	}
	rows, err := r.DB.Query(ctx, `SELECT a.id,u.email,a.action,a.resource_type,a.resource_id,a.reason,a.created_at FROM audit_logs a LEFT JOIN users u ON u.id=a.actor_user_id WHERE ($1='' OR a.action ILIKE '%'||$1||'%') AND ($2='' OR a.resource_type=$2) ORDER BY a.created_at DESC,a.id DESC LIMIT $3 OFFSET $4`, action, resourceType, limit, (page-1)*limit)
	if err != nil {
		return AuditPage{}, err
	}
	defer rows.Close()
	out := make([]AuditEntry, 0)
	for rows.Next() {
		var a AuditEntry
		if err := rows.Scan(&a.ID, &a.ActorEmail, &a.Action, &a.ResourceType, &a.ResourceID, &a.Reason, &a.CreatedAt); err != nil {
			return AuditPage{}, err
		}
		out = append(out, a)
	}
	if err := rows.Err(); err != nil {
		return AuditPage{}, err
	}
	return AuditPage{Items: out, Page: page, Limit: limit, Total: total}, nil
}

type Payment struct {
	ID                    string    `json:"id"`
	OrderReference        string    `json:"orderReference"`
	UserEmail             string    `json:"userEmail"`
	Provider              string    `json:"provider"`
	AmountMinor           int64     `json:"amountMinor"`
	Currency              string    `json:"currency"`
	Status                string    `json:"status"`
	ProviderTransactionID *string   `json:"providerTransactionId"`
	CreatedAt             time.Time `json:"createdAt"`
	UpdatedAt             time.Time `json:"updatedAt"`
}
type PaymentPage struct {
	Items []Payment `json:"items"`
	Page  int       `json:"page"`
	Limit int       `json:"limit"`
	Total int64     `json:"total"`
}

func (r *Repository) ListPayments(ctx context.Context, page, limit int, status, provider, search string) (PaymentPage, error) {
	page, limit = pageBounds(page, limit)
	status = strings.ToUpper(strings.TrimSpace(status))
	provider = strings.ToLower(strings.TrimSpace(provider))
	search = strings.TrimSpace(search)
	like := "%" + search + "%"
	var total int64
	if err := r.DB.QueryRow(ctx, `SELECT count(*) FROM payments p JOIN certificate_orders o ON o.id=p.certificate_order_id JOIN users u ON u.id=o.user_id WHERE ($1='' OR p.status=$1) AND ($2='' OR p.provider=$2) AND ($3='' OR o.order_reference ILIKE $4 OR u.email ILIKE $4 OR COALESCE(p.provider_transaction_id,'') ILIKE $4)`, status, provider, search, like).Scan(&total); err != nil {
		return PaymentPage{}, err
	}
	rows, err := r.DB.Query(ctx, `SELECT p.id,o.order_reference,u.email,p.provider,p.amount_minor,p.currency,p.status,p.provider_transaction_id,p.created_at,p.updated_at FROM payments p JOIN certificate_orders o ON o.id=p.certificate_order_id JOIN users u ON u.id=o.user_id WHERE ($1='' OR p.status=$1) AND ($2='' OR p.provider=$2) AND ($3='' OR o.order_reference ILIKE $4 OR u.email ILIKE $4 OR COALESCE(p.provider_transaction_id,'') ILIKE $4) ORDER BY p.created_at DESC,p.id DESC LIMIT $5 OFFSET $6`, status, provider, search, like, limit, (page-1)*limit)
	if err != nil {
		return PaymentPage{}, err
	}
	defer rows.Close()
	items := make([]Payment, 0)
	for rows.Next() {
		var p Payment
		if err := rows.Scan(&p.ID, &p.OrderReference, &p.UserEmail, &p.Provider, &p.AmountMinor, &p.Currency, &p.Status, &p.ProviderTransactionID, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return PaymentPage{}, err
		}
		items = append(items, p)
	}
	if err := rows.Err(); err != nil {
		return PaymentPage{}, err
	}
	return PaymentPage{Items: items, Page: page, Limit: limit, Total: total}, nil
}

type Contributor struct {
	UserID  string `json:"userId"`
	Email   string `json:"email"`
	Name    string `json:"name"`
	Courses int64  `json:"courses"`
	Role    string `json:"role"`
}

func (r *Repository) Contributors(ctx context.Context) ([]Contributor, error) {
	rows, err := r.DB.Query(ctx, `SELECT u.id,u.email,COALESCE(NULLIF(trim(concat_ws(' ',u.first_name,u.last_name)),''),u.username,u.email),count(DISTINCT cs.course_id),cs.assignment_role FROM course_staff cs JOIN users u ON u.id=cs.user_id GROUP BY u.id,u.email,u.first_name,u.last_name,u.username,cs.assignment_role ORDER BY count(DISTINCT cs.course_id) DESC,u.email`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Contributor, 0)
	for rows.Next() {
		var v Contributor
		if err := rows.Scan(&v.UserID, &v.Email, &v.Name, &v.Courses, &v.Role); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

type RewardLeader struct {
	UserID       string `json:"userId"`
	Email        string `json:"email"`
	Points       int64  `json:"points"`
	Transactions int64  `json:"transactions"`
}

func (r *Repository) RewardLeaders(ctx context.Context, limit int) ([]RewardLeader, error) {
	if limit < 1 {
		limit = 25
	}
	if limit > 100 {
		limit = 100
	}
	rows, err := r.DB.Query(ctx, `SELECT u.id,u.email,COALESCE(sum(x.points),0)::bigint,count(x.id)::bigint FROM users u JOIN xp_transactions x ON x.user_id=u.id GROUP BY u.id,u.email ORDER BY sum(x.points) DESC,u.email LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]RewardLeader, 0)
	for rows.Next() {
		var v RewardLeader
		if err := rows.Scan(&v.UserID, &v.Email, &v.Points, &v.Transactions); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
