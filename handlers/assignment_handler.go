package handlers

import (
	"educonnect-api/models"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

type AssignmentHandler struct {
	db *gorm.DB
}

func NewAssignmentHandler(db *gorm.DB) *AssignmentHandler {
	return &AssignmentHandler{db: db}
}

type AssignmentInput struct {
	Title       string    `json:"title"`
	Subject     string    `json:"subject"`
	DueDate     time.Time `json:"due_date"`
	Points      int       `json:"points"`
	Description string    `json:"description"`
}

type SubmitAssignmentRequest struct {
	FileURL string `json:"file_url"`
}

type GradeSubmissionRequest struct {
	Score *float64 `json:"score"`
}

func (h *AssignmentHandler) GetAll(c echo.Context) error {
	var assignments []models.Assignment
	query := h.db.Order("due_date ASC")

	if subject := strings.TrimSpace(c.QueryParam("subject")); subject != "" {
		query = query.Where("subject ILIKE ?", "%"+subject+"%")
	}

	if err := query.Find(&assignments).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal mengambil daftar tugas"})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"data": assignments,
	})
}

func (h *AssignmentHandler) GetSubmissions(c echo.Context) error {
	limit := 50
	if rawLimit := c.QueryParam("limit"); rawLimit != "" {
		parsedLimit, err := strconv.Atoi(rawLimit)
		if err != nil || parsedLimit < 1 || parsedLimit > 100 {
			return c.JSON(http.StatusBadRequest, map[string]string{
				"error": "Parameter limit harus berupa angka antara 1 dan 100",
			})
		}
		limit = parsedLimit
	}

	var submissions []models.AssignmentSubmission
	if err := h.db.
		Preload("Assignment").
		Preload("Student").
		Order("submitted_at DESC NULLS LAST").
		Limit(limit).
		Find(&submissions).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Gagal mengambil daftar pengumpulan tugas",
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"data": submissions,
	})
}

func (h *AssignmentHandler) GetMySubmissions(c echo.Context) error {
	studentID, ok := c.Get("user_id").(uuid.UUID)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "User ID tidak valid"})
	}

	var submissions []models.AssignmentSubmission
	if err := h.db.
		Preload("Assignment").
		Where("student_id = ?", studentID).
		Order("submitted_at DESC NULLS LAST").
		Find(&submissions).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Gagal mengambil pengumpulan tugas siswa",
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"data": submissions,
	})
}

func taskGradeCategory(title string) string {
	category := strings.TrimSpace(title)
	if category == "" {
		category = "Tugas"
	}
	runes := []rune(category)
	if len(runes) > 50 {
		return string(runes[:50])
	}
	return category
}

func (h *AssignmentHandler) GradeSubmission(c echo.Context) error {
	submissionID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "ID pengumpulan tidak valid"})
	}

	var req GradeSubmissionRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Format request tidak valid"})
	}
	if req.Score == nil || *req.Score < 0 || *req.Score > 100 {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Nilai harus berupa angka antara 0 dan 100",
		})
	}

	var submission models.AssignmentSubmission
	if err := h.db.
		Preload("Assignment").
		Preload("Student").
		First(&submission, "id = ?", submissionID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Pengumpulan tugas tidak ditemukan"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Gagal mengambil pengumpulan tugas",
		})
	}
	if submission.Assignment == nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Tugas untuk pengumpulan ini tidak ditemukan",
		})
	}

	now := time.Now()
	category := taskGradeCategory(submission.Assignment.Title)
	var grade models.Grade
	err = h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&submission).Update("score", *req.Score).Error; err != nil {
			return err
		}

		err := tx.Where("assignment_submission_id = ?", submission.ID).First(&grade).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			grade = models.Grade{
				StudentID:              submission.StudentID,
				AssignmentSubmissionID: &submission.ID,
				Subject:                submission.Assignment.Subject,
				Category:               category,
				Score:                  *req.Score,
				MaxScore:               100,
				Date:                   now,
			}
			return tx.Create(&grade).Error
		}
		if err != nil {
			return err
		}

		grade.Subject = submission.Assignment.Subject
		grade.Category = category
		grade.Score = *req.Score
		grade.MaxScore = 100
		grade.Date = now
		return tx.Save(&grade).Error
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Gagal menyimpan nilai tugas",
		})
	}

	submission.Score = req.Score
	grade.Student = submission.Student
	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "Nilai tugas berhasil disimpan",
		"data":    submission,
		"grade":   grade,
	})
}

func (h *AssignmentHandler) GetByID(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "ID tugas tidak valid"})
	}

	var assignment models.Assignment
	if err := h.db.First(&assignment, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Tugas tidak ditemukan"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal mengambil detail tugas"})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"data": assignment,
	})
}

func (h *AssignmentHandler) Create(c echo.Context) error {
	var input AssignmentInput
	if err := c.Bind(&input); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Format request tidak valid"})
	}

	input.Title = strings.TrimSpace(input.Title)
	input.Subject = strings.TrimSpace(input.Subject)
	if input.Title == "" || input.Subject == "" || input.DueDate.IsZero() {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Judul, mata pelajaran, dan tenggat waktu (due_date) wajib diisi",
		})
	}

	points := input.Points
	if points <= 0 {
		points = 100
	}

	assignment := models.Assignment{
		Title:       input.Title,
		Subject:     input.Subject,
		DueDate:     input.DueDate,
		Points:      points,
		Description: strings.TrimSpace(input.Description),
	}

	if err := h.db.Create(&assignment).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal membuat tugas"})
	}

	return c.JSON(http.StatusCreated, map[string]interface{}{
		"message": "Tugas berhasil dibuat",
		"data":    assignment,
	})
}

func (h *AssignmentHandler) Update(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "ID tugas tidak valid"})
	}

	var assignment models.Assignment
	if err := h.db.First(&assignment, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Tugas tidak ditemukan"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal mencari tugas"})
	}

	var input AssignmentInput
	if err := c.Bind(&input); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Format request tidak valid"})
	}

	if title := strings.TrimSpace(input.Title); title != "" {
		assignment.Title = title
	}
	if subject := strings.TrimSpace(input.Subject); subject != "" {
		assignment.Subject = subject
	}
	if !input.DueDate.IsZero() {
		assignment.DueDate = input.DueDate
	}
	if input.Points > 0 {
		assignment.Points = input.Points
	}
	if input.Description != "" {
		assignment.Description = strings.TrimSpace(input.Description)
	}

	if err := h.db.Save(&assignment).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal memperbarui tugas"})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "Tugas berhasil diperbarui",
		"data":    assignment,
	})
}

func (h *AssignmentHandler) Delete(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "ID tugas tidak valid"})
	}

	res := h.db.Delete(&models.Assignment{}, "id = ?", id)
	if res.Error != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal menghapus tugas"})
	}
	if res.RowsAffected == 0 {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Tugas tidak ditemukan"})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Tugas berhasil dihapus"})
}

func (h *AssignmentHandler) Submit(c echo.Context) error {
	assignmentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "ID tugas tidak valid"})
	}

	studentID, ok := c.Get("user_id").(uuid.UUID)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "User ID tidak valid"})
	}

	var req SubmitAssignmentRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Format request tidak valid"})
	}

	req.FileURL = strings.TrimSpace(req.FileURL)
	if req.FileURL == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "file_url wajib diisi"})
	}

	var assignment models.Assignment
	if err := h.db.First(&assignment, "id = ?", assignmentID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Tugas tidak ditemukan"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal memeriksa tugas"})
	}

	now := time.Now()
	status := models.StatusSudah
	if now.After(assignment.DueDate) {
		status = models.StatusTerlambat
	}

	var submission models.AssignmentSubmission
	err = h.db.Where("assignment_id = ? AND student_id = ?", assignmentID, studentID).First(&submission).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		submission = models.AssignmentSubmission{
			AssignmentID: assignmentID,
			StudentID:    studentID,
			FileURL:      req.FileURL,
			Status:       status,
			SubmittedAt:  &now,
		}
		if err := h.db.Create(&submission).Error; err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal mengumpulkan tugas"})
		}
	} else if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal memeriksa pengumpulan tugas"})
	} else {
		submission.FileURL = req.FileURL
		submission.Status = status
		submission.SubmittedAt = &now
		if err := h.db.Save(&submission).Error; err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal memperbarui pengumpulan tugas"})
		}
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "Tugas berhasil dikumpulkan",
		"data":    submission,
	})
}
