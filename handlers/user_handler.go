package handlers

import (
	"educonnect-api/models"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type CreateUserRequest struct {
	Name       string `json:"name"`
	Email      string `json:"email"`
	Password   string `json:"password"`
	Role       string `json:"role"`
	Class      string `json:"class"`
	NISN       string `json:"nisn"`
	NIP        string `json:"n_ip"`
	Subject    string `json:"subject"`
	Department string `json:"department"`
}

type UserHandler struct {
	DB *gorm.DB
}

func isPgUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return true
	}
	return strings.Contains(strings.ToLower(err.Error()), "duplicate key") ||
		strings.Contains(strings.ToLower(err.Error()), "unique constraint")
}

func (h *UserHandler) GetAll(c echo.Context) error {
	var users []models.User
	query := h.DB.Order("created_at DESC")

	if role := strings.TrimSpace(strings.ToLower(c.QueryParam("role"))); role != "" && role != "all" {
		query = query.Where("role = ?", role)
	}

	if err := query.Find(&users).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"error": "Gagal mengambil data pengguna dari database",
		})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"data": users,
	})
}

func (h *UserHandler) Create(c echo.Context) error {
	var req CreateUserRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"error": "Format body request tidak valid",
		})
	}

	name := strings.TrimSpace(req.Name)
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if name == "" || email == "" {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"error": "Nama dan email wajib diisi",
		})
	}

	parsedRole := models.Role(strings.TrimSpace(strings.ToLower(req.Role)))
	switch parsedRole {
	case models.RoleStudent, models.RoleTeacher, models.RoleAdmin:
	case "":
		parsedRole = models.RoleStudent
	default:
		return c.JSON(http.StatusBadRequest, echo.Map{
			"error": "Role harus berupa student, teacher, atau admin",
		})
	}

	rawPass := strings.TrimSpace(req.Password)
	if rawPass == "" {
		rawPass = "EduConnect123!"
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(rawPass), bcrypt.DefaultCost)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"error": "Gagal mengenkripsi password",
		})
	}

	nisn := strings.TrimSpace(req.NISN)
	nip := strings.TrimSpace(req.NIP)
	department := strings.TrimSpace(req.Department)

	if parsedRole == models.RoleStudent && nip == "" {
		nip = "-"
	}
	if parsedRole != models.RoleStudent && nisn == "" {
		nisn = "-"
	}
	if department == "" {
		department = "-"
	}

	user := models.User{
		Name:       name,
		Email:      email,
		Password:   string(hashed),
		Role:       parsedRole,
		Class:      strings.TrimSpace(req.Class),
		NISN:       nisn,
		NIP:        nip,
		Subject:    strings.TrimSpace(req.Subject),
		Department: department,
		XP:         0,
		Level:      1,
		Status:     "Aktif",
	}

	if user.ID == uuid.Nil {
		user.ID = uuid.New()
	}

	if err := h.DB.Create(&user).Error; err != nil {
		if isPgUniqueViolation(err) {
			return c.JSON(http.StatusConflict, echo.Map{
				"error": "Email sudah terdaftar",
			})
		}
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"error": "Gagal menyimpan pengguna ke database",
		})
	}

	return c.JSON(http.StatusCreated, echo.Map{
		"data": user,
	})
}
