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

type AnnouncementHandler struct {
	db *gorm.DB
}

func NewAnnouncementHandler(db *gorm.DB) *AnnouncementHandler {
	return &AnnouncementHandler{db: db}
}

type AnnouncementInput struct {
	Title      string `json:"title"`
	Content    string `json:"content"`
	TargetRole string `json:"target_role"`
}

func (h *AnnouncementHandler) GetAll(c echo.Context) error {
	role, _ := c.Get("role").(models.Role)

	var announcements []models.Announcement
	query := h.db.Preload("Author").Order("created_at DESC")

	if role == models.RoleStudent || role == models.RoleTeacher {
		query = query.Where("target_role IN ?", []string{"all", string(role)})
	}

	if err := query.Find(&announcements).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal mengambil pengumuman"})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"data": announcements,
	})
}

func (h *AnnouncementHandler) GetByID(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "ID pengumuman tidak valid"})
	}

	var announcement models.Announcement
	if err := h.db.Preload("Author").First(&announcement, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Pengumuman tidak ditemukan"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal mengambil detail pengumuman"})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"data": announcement,
	})
}

func (h *AnnouncementHandler) Create(c echo.Context) error {
	authorID, ok := c.Get("user_id").(uuid.UUID)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "User ID tidak valid"})
	}

	var input AnnouncementInput
	if err := c.Bind(&input); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Format request tidak valid"})
	}

	input.Title = strings.TrimSpace(input.Title)
	input.Content = strings.TrimSpace(input.Content)
	targetRole := strings.ToLower(strings.TrimSpace(input.TargetRole))
	if targetRole == "" {
		targetRole = "all"
	}

	if input.Title == "" || input.Content == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Title dan content wajib diisi"})
	}

	announcement := models.Announcement{
		Title:      input.Title,
		Content:    input.Content,
		AuthorID:   authorID,
		TargetRole: targetRole,
	}

	if err := h.db.Create(&announcement).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal membuat pengumuman"})
	}

	return c.JSON(http.StatusCreated, map[string]interface{}{
		"message": "Pengumuman berhasil dibuat",
		"data":    announcement,
	})
}

func (h *AnnouncementHandler) Update(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "ID pengumuman tidak valid"})
	}

	var announcement models.Announcement
	if err := h.db.First(&announcement, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Pengumuman tidak ditemukan"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal mencari pengumuman"})
	}

	var input AnnouncementInput
	if err := c.Bind(&input); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Format request tidak valid"})
	}

	if v := strings.TrimSpace(input.Title); v != "" {
		announcement.Title = v
	}
	if v := strings.TrimSpace(input.Content); v != "" {
		announcement.Content = v
	}
	if v := strings.ToLower(strings.TrimSpace(input.TargetRole)); v != "" {
		announcement.TargetRole = v
	}

	if err := h.db.Save(&announcement).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal memperbarui pengumuman"})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "Pengumuman berhasil diperbarui",
		"data":    announcement,
	})
}

func (h *AnnouncementHandler) Delete(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "ID pengumuman tidak valid"})
	}

	res := h.db.Delete(&models.Announcement{}, "id = ?", id)
	if res.Error != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal menghapus pengumuman"})
	}
	if res.RowsAffected == 0 {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Pengumuman tidak ditemukan"})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Pengumuman berhasil dihapus"})
}
