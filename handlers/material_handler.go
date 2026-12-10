package handlers

import (
	"educonnect-api/models"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

type MaterialHandler struct {
	db *gorm.DB
}

func NewMaterialHandler(db *gorm.DB) *MaterialHandler {
	return &MaterialHandler{db: db}
}

type MaterialInput struct {
	Title       string `json:"title"`
	Subject     string `json:"subject"`
	FileURL     string `json:"file_url"`
	Description string `json:"description"`
}

func (h *MaterialHandler) GetAll(c echo.Context) error {
	var materials []models.Material
	query := h.db.Preload("Teacher").Order("created_at DESC")

	subject := strings.TrimSpace(c.QueryParam("subject"))
	if subject != "" {
		query = query.Where("subject ILIKE ?", "%"+subject+"%")
	}

	if err := query.Find(&materials).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal mengambil daftar materi"})
	}

	if subject != "" && len(materials) == 0 {
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": "Materi untuk mata pelajaran tersebut tidak ditemukan",
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"data": materials,
	})
}

func (h *MaterialHandler) GetByID(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "ID materi tidak valid"})
	}

	var material models.Material
	if err := h.db.Preload("Teacher").First(&material, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Materi tidak ditemukan"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal mengambil detail materi"})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"data": material,
	})
}

func (h *MaterialHandler) Create(c echo.Context) error {
	teacherID, ok := c.Get("user_id").(uuid.UUID)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "User ID tidak valid"})
	}

	var input MaterialInput
	if err := c.Bind(&input); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Format request tidak valid"})
	}

	input.Title = strings.TrimSpace(input.Title)
	input.Subject = strings.TrimSpace(input.Subject)
	if input.Title == "" || input.Subject == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Judul dan mata pelajaran wajib diisi"})
	}

	material := models.Material{
		Title:       input.Title,
		Subject:     input.Subject,
		TeacherID:   teacherID,
		FileURL:     strings.TrimSpace(input.FileURL),
		Description: strings.TrimSpace(input.Description),
	}

	if err := h.db.Create(&material).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal menyimpan materi"})
	}

	return c.JSON(http.StatusCreated, map[string]interface{}{
		"message": "Materi berhasil ditambahkan",
		"data":    material,
	})
}

func (h *MaterialHandler) Update(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "ID materi tidak valid"})
	}

	var material models.Material
	if err := h.db.First(&material, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Materi tidak ditemukan"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal mencari materi"})
	}

	var input MaterialInput
	if err := c.Bind(&input); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Format request tidak valid"})
	}

	if title := strings.TrimSpace(input.Title); title != "" {
		material.Title = title
	}
	if subject := strings.TrimSpace(input.Subject); subject != "" {
		material.Subject = subject
	}
	if input.FileURL != "" {
		material.FileURL = strings.TrimSpace(input.FileURL)
	}
	if input.Description != "" {
		material.Description = strings.TrimSpace(input.Description)
	}

	if err := h.db.Save(&material).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal memperbarui materi"})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "Materi berhasil diperbarui",
		"data":    material,
	})
}

func (h *MaterialHandler) Delete(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "ID materi tidak valid"})
	}

	res := h.db.Delete(&models.Material{}, "id = ?", id)
	if res.Error != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal menghapus materi"})
	}
	if res.RowsAffected == 0 {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Materi tidak ditemukan"})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Materi berhasil dihapus"})
}
