package handlers

import (
	"educonnect-api/models"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

type GradeHandler struct {
	db *gorm.DB
}

func NewGradeHandler(db *gorm.DB) *GradeHandler {
	return &GradeHandler{db: db}
}

type GradeInput struct {
	StudentID uuid.UUID  `json:"student_id"`
	Subject   string     `json:"subject"`
	Category  string     `json:"category"`
	Score     float64    `json:"score"`
	MaxScore  float64    `json:"max_score"`
	Date      *time.Time `json:"date"`
}

func (h *GradeHandler) GetAll(c echo.Context) error {
	userID, ok := c.Get("user_id").(uuid.UUID)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "User ID tidak valid"})
	}
	role, _ := c.Get("role").(models.Role)

	var grades []models.Grade
	query := h.db.Preload("Student").Order("date DESC")

	if role == models.RoleStudent {
		query = query.Where("student_id = ?", userID)
	} else if studentParam := strings.TrimSpace(c.QueryParam("student_id")); studentParam != "" {
		parsedStudentID, err := uuid.Parse(studentParam)
		if err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "student_id tidak valid"})
		}
		query = query.Where("student_id = ?", parsedStudentID)
	}

	subjectParam := strings.TrimSpace(c.QueryParam("subject"))
	if subjectParam != "" {
		query = query.Where("subject ILIKE ?", "%"+subjectParam+"%")
	}

	if err := query.Find(&grades).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal mengambil data nilai"})
	}

	if subjectParam != "" && len(grades) == 0 {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Nilai untuk mata pelajaran tersebut tidak ditemukan"})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"data": grades,
	})
}

func (h *GradeHandler) GetByID(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "ID nilai tidak valid"})
	}

	userID, ok := c.Get("user_id").(uuid.UUID)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "User ID tidak valid"})
	}
	role, _ := c.Get("role").(models.Role)

	var grade models.Grade
	if err := h.db.Preload("Student").First(&grade, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Data nilai tidak ditemukan"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal mengambil detail nilai"})
	}

	if role == models.RoleStudent && grade.StudentID != userID {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "Anda tidak berhak melihat nilai siswa lain"})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"data": grade,
	})
}

func (h *GradeHandler) Create(c echo.Context) error {
	var input GradeInput
	if err := c.Bind(&input); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Format request tidak valid"})
	}

	input.Subject = strings.TrimSpace(input.Subject)
	input.Category = strings.TrimSpace(input.Category)

	if input.StudentID == uuid.Nil || input.Subject == "" || input.Category == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "student_id, subject, dan category wajib diisi",
		})
	}

	var student models.User
	if err := h.db.First(&student, "id = ?", input.StudentID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Siswa tidak ditemukan"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal memvalidasi siswa"})
	}

	maxScore := input.MaxScore
	if maxScore <= 0 {
		maxScore = 100
	}

	gradeDate := time.Now()
	if input.Date != nil && !input.Date.IsZero() {
		gradeDate = *input.Date
	}

	grade := models.Grade{
		StudentID: input.StudentID,
		Subject:   input.Subject,
		Category:  input.Category,
		Score:     input.Score,
		MaxScore:  maxScore,
		Date:      gradeDate,
	}

	if err := h.db.Create(&grade).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal menyimpan nilai"})
	}

	return c.JSON(http.StatusCreated, map[string]interface{}{
		"message": "Nilai berhasil dicatat",
		"data":    grade,
	})
}

func (h *GradeHandler) Update(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "ID nilai tidak valid"})
	}

	var grade models.Grade
	if err := h.db.First(&grade, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Data nilai tidak ditemukan"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal mencari data nilai"})
	}

	var input GradeInput
	if err := c.Bind(&input); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Format request tidak valid"})
	}

	if v := strings.TrimSpace(input.Subject); v != "" {
		grade.Subject = v
	}
	if v := strings.TrimSpace(input.Category); v != "" {
		grade.Category = v
	}
	if input.Score >= 0 {
		grade.Score = input.Score
	}
	if input.MaxScore > 0 {
		grade.MaxScore = input.MaxScore
	}
	if input.Date != nil && !input.Date.IsZero() {
		grade.Date = *input.Date
	}

	if err := h.db.Save(&grade).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal memperbarui nilai"})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "Nilai berhasil diperbarui",
		"data":    grade,
	})
}

func (h *GradeHandler) Delete(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "ID nilai tidak valid"})
	}

	res := h.db.Delete(&models.Grade{}, "id = ?", id)
	if res.Error != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal menghapus nilai"})
	}
	if res.RowsAffected == 0 {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Data nilai tidak ditemukan"})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Nilai berhasil dihapus"})
}
