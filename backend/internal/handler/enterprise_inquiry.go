package handler

import (
	"database/sql"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type EnterpriseInquiryHandler struct {
	db *sql.DB
}

func NewEnterpriseInquiryHandler(db *sql.DB) *EnterpriseInquiryHandler {
	return &EnterpriseInquiryHandler{db: db}
}

type enterpriseInquiryFields struct {
	CompanyName   string `json:"company_name"`
	ContactMethod string `json:"contact_method"`
	ContactName   string `json:"contact_name"`
	Requirements  string `json:"requirements"`
}

type enterpriseInquiry struct {
	enterpriseInquiryFields
	ID        int64     `json:"id"`
	CreatedAt time.Time `json:"created_at"`
}

func (h *EnterpriseInquiryHandler) Create(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 32<<10)
	var input enterpriseInquiryFields
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, "Invalid enterprise inquiry")
		return
	}

	input.CompanyName = strings.TrimSpace(input.CompanyName)
	input.ContactMethod = strings.TrimSpace(input.ContactMethod)
	input.ContactName = strings.TrimSpace(input.ContactName)
	input.Requirements = strings.TrimSpace(input.Requirements)
	if !validInquiryField(input.CompanyName, 1, 160) ||
		!validInquiryField(input.ContactMethod, 1, 160) ||
		!validInquiryField(input.ContactName, 1, 80) ||
		!validInquiryField(input.Requirements, 0, 2000) {
		response.BadRequest(c, "Enter a company name, contact method, and contact name within the field limits")
		return
	}

	if _, err := h.db.ExecContext(c.Request.Context(), `
		INSERT INTO enterprise_inquiries (company_name, contact_method, contact_name, requirements)
		VALUES ($1, $2, $3, $4)
	`, input.CompanyName, input.ContactMethod, input.ContactName, input.Requirements); err != nil {
		inquiryDatabaseError(c, err)
		return
	}
	response.Success(c, nil)
}

func validInquiryField(value string, minLength, maxLength int) bool {
	length := utf8.RuneCountInString(value)
	return length >= minLength && length <= maxLength && !strings.ContainsRune(value, 0)
}

func (h *EnterpriseInquiryHandler) List(c *gin.Context) {
	// Contact details are only available in an authenticated administrator session.
	if c.GetString("auth_method") != "jwt" {
		response.Forbidden(c, "An administrator session is required")
		return
	}
	c.Header("Cache-Control", "no-store")
	page, pageSize := response.ParsePagination(c)
	ctx := c.Request.Context()
	var total int64
	if err := h.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM enterprise_inquiries").Scan(&total); err != nil {
		inquiryDatabaseError(c, err)
		return
	}
	rows, err := h.db.QueryContext(ctx, `
		SELECT id, company_name, contact_method, contact_name, requirements, created_at
		FROM enterprise_inquiries ORDER BY id DESC LIMIT $1 OFFSET $2
	`, pageSize, (int64(page)-1)*int64(pageSize))
	if err != nil {
		inquiryDatabaseError(c, err)
		return
	}
	defer func() { _ = rows.Close() }()

	items := make([]enterpriseInquiry, 0, pageSize)
	for rows.Next() {
		var item enterpriseInquiry
		if err := rows.Scan(&item.ID, &item.CompanyName, &item.ContactMethod,
			&item.ContactName, &item.Requirements, &item.CreatedAt); err != nil {
			inquiryDatabaseError(c, err)
			return
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		inquiryDatabaseError(c, err)
		return
	}
	response.Paginated(c, items, total, page, pageSize)
}

func inquiryDatabaseError(c *gin.Context, err error) {
	slog.Error("enterprise inquiry database operation failed", "error", err)
	response.InternalError(c, "Enterprise inquiry service is temporarily unavailable")
}
