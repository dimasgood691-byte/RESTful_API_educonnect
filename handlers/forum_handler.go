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

type ForumHandler struct {
	db *gorm.DB
}

func NewForumHandler(db *gorm.DB) *ForumHandler {
	return &ForumHandler{db: db}
}

type ThreadInput struct {
	Title    string `json:"title"`
	Category string `json:"category"`
	Content  string `json:"content"`
}

type ReplyInput struct {
	Content string `json:"content"`
}

func (h *ForumHandler) GetThreads(c echo.Context) error {
	var threads []models.ForumThread
	query := h.db.
		Preload("Author").
		Preload("Replies", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at ASC")
		}).
		Preload("Replies.Author").
		Order("created_at DESC")

	categoryParam := strings.TrimSpace(c.QueryParam("category"))
	if categoryParam != "" {
		query = query.Where("category ILIKE ?", "%"+categoryParam+"%")
	}

	if err := query.Find(&threads).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal mengambil thread forum"})
	}

	if categoryParam != "" && len(threads) == 0 {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Thread untuk kategori tersebut tidak ditemukan"})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"data": threads,
	})
}

func (h *ForumHandler) GetThreadByID(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "ID thread tidak valid"})
	}

	var thread models.ForumThread
	err = h.db.
		Preload("Author").
		Preload("Replies", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at ASC")
		}).
		Preload("Replies.Author").
		First(&thread, "id = ?", id).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Thread tidak ditemukan"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal mengambil detail thread"})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"data": thread,
	})
}

func (h *ForumHandler) CreateThread(c echo.Context) error {
	authorID, ok := c.Get("user_id").(uuid.UUID)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "User ID tidak valid"})
	}

	var input ThreadInput
	if err := c.Bind(&input); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Format request tidak valid"})
	}

	input.Title = strings.TrimSpace(input.Title)
	input.Category = strings.TrimSpace(input.Category)
	input.Content = strings.TrimSpace(input.Content)

	if input.Title == "" || input.Category == "" || input.Content == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Title, category, dan content wajib diisi",
		})
	}

	thread := models.ForumThread{
		Title:        input.Title,
		AuthorID:     authorID,
		Category:     input.Category,
		Content:      input.Content,
		RepliesCount: 0,
	}

	if err := h.db.Create(&thread).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal membuat thread"})
	}

	return c.JSON(http.StatusCreated, map[string]interface{}{
		"message": "Thread berhasil dibuat",
		"data":    thread,
	})
}

func (h *ForumHandler) UpdateThread(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "ID thread tidak valid"})
	}

	userID, ok := c.Get("user_id").(uuid.UUID)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "User ID tidak valid"})
	}
	role, _ := c.Get("role").(models.Role)

	var thread models.ForumThread
	if err := h.db.First(&thread, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Thread tidak ditemukan"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal mencari thread"})
	}

	if thread.AuthorID != userID && role != models.RoleAdmin {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "Anda tidak berhak mengubah thread ini"})
	}

	var input ThreadInput
	if err := c.Bind(&input); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Format request tidak valid"})
	}

	if v := strings.TrimSpace(input.Title); v != "" {
		thread.Title = v
	}
	if v := strings.TrimSpace(input.Category); v != "" {
		thread.Category = v
	}
	if v := strings.TrimSpace(input.Content); v != "" {
		thread.Content = v
	}

	if err := h.db.Save(&thread).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal memperbarui thread"})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "Thread berhasil diperbarui",
		"data":    thread,
	})
}

func (h *ForumHandler) DeleteThread(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "ID thread tidak valid"})
	}

	userID, ok := c.Get("user_id").(uuid.UUID)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "User ID tidak valid"})
	}
	role, _ := c.Get("role").(models.Role)

	var thread models.ForumThread
	if err := h.db.First(&thread, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Thread tidak ditemukan"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal mencari thread"})
	}

	if thread.AuthorID != userID && role != models.RoleAdmin && role != models.RoleTeacher {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "Anda tidak berhak menghapus thread ini"})
	}

	err = h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("thread_id = ?", thread.ID).Delete(&models.ForumReply{}).Error; err != nil {
			return err
		}
		return tx.Delete(&thread).Error
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal menghapus thread"})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Thread berhasil dihapus"})
}

func (h *ForumHandler) CreateReply(c echo.Context) error {
	threadID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "ID thread tidak valid"})
	}

	authorID, ok := c.Get("user_id").(uuid.UUID)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "User ID tidak valid"})
	}

	var input ReplyInput
	if err := c.Bind(&input); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Format request tidak valid"})
	}

	input.Content = strings.TrimSpace(input.Content)
	if input.Content == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Isi balasan (content) wajib diisi"})
	}

	var thread models.ForumThread
	if err := h.db.First(&thread, "id = ?", threadID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Thread tidak ditemukan"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal memeriksa thread"})
	}

	var reply models.ForumReply
	err = h.db.Transaction(func(tx *gorm.DB) error {
		reply = models.ForumReply{
			ThreadID: threadID,
			AuthorID: authorID,
			Content:  input.Content,
		}
		if err := tx.Create(&reply).Error; err != nil {
			return err
		}
		if err := tx.Preload("Author").First(&reply, "id = ?", reply.ID).Error; err != nil {
			return err
		}

		return tx.Model(&models.ForumThread{}).
			Where("id = ?", threadID).
			UpdateColumn("replies_count", gorm.Expr("replies_count + 1")).Error
	})

	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal menyimpan balasan"})
	}

	return c.JSON(http.StatusCreated, map[string]interface{}{
		"message": "Balasan berhasil dikirim",
		"data":    reply,
	})
}
