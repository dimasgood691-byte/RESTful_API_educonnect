package handlers

import (
	"bytes"
	"educonnect-api/config"
	"educonnect-api/models"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

type AIHandler struct {
	db  *gorm.DB
	cfg *config.Config
}

func NewAIHandler(db *gorm.DB, cfg *config.Config) *AIHandler {
	return &AIHandler{db: db, cfg: cfg}
}

type aiChatRequest struct {
	Message string `json:"message"`
}

func (h *AIHandler) GetHistory(c echo.Context) error {
	userID, ok := c.Get("user_id").(uuid.UUID)
	if !ok || userID == uuid.Nil {
		return c.JSON(http.StatusUnauthorized, echo.Map{"error": "User tidak terautentikasi"})
	}

	var messages []models.AIMessage
	if err := h.db.Where("user_id = ?", userID).Order("created_at ASC").Limit(50).Find(&messages).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Gagal mengambil riwayat chat AI"})
	}

	return c.JSON(http.StatusOK, echo.Map{"data": messages})
}

func (h *AIHandler) ClearHistory(c echo.Context) error {
	userID, ok := c.Get("user_id").(uuid.UUID)
	if !ok || userID == uuid.Nil {
		return c.JSON(http.StatusUnauthorized, echo.Map{"error": "User tidak terautentikasi"})
	}

	if err := h.db.Where("user_id = ?", userID).Delete(&models.AIMessage{}).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Gagal menghapus riwayat chat AI"})
	}

	return c.JSON(http.StatusOK, echo.Map{"message": "Riwayat chat AI berhasil dihapus"})
}

func (h *AIHandler) Chat(c echo.Context) error {
	userID, ok := c.Get("user_id").(uuid.UUID)
	if !ok || userID == uuid.Nil {
		return c.JSON(http.StatusUnauthorized, echo.Map{"error": "User tidak terautentikasi"})
	}

	var req aiChatRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Format request tidak valid"})
	}

	msg := strings.TrimSpace(req.Message)
	if msg == "" {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Pesan tidak boleh kosong"})
	}

	if h.cfg == nil || strings.TrimSpace(h.cfg.GeminiAPIKey) == "" {
		return c.JSON(http.StatusServiceUnavailable, echo.Map{
			"error": "GEMINI_API_KEY belum dikonfigurasi di environment server",
		})
	}

	var recent []models.AIMessage
	_ = h.db.Where("user_id = ?", userID).Order("created_at DESC").Limit(10).Find(&recent).Error
	for i, j := 0, len(recent)-1; i < j; i, j = i+1, j-1 {
		recent[i], recent[j] = recent[j], recent[i]
	}

	userRole, _ := c.Get("role").(string)
	if strings.TrimSpace(userRole) == "" {
		userRole = "student"
	}

	systemInstruction := fmt.Sprintf(
		"Kamu adalah asisten belajar AI di platform sekolah EduConnect. Peran pengguna saat ini adalah %s. Jawab dengan jelas, terstruktur, ramah, dan gunakan Bahasa Indonesia.",
		userRole,
	)

	contents := make([]map[string]any, 0, len(recent)+1)
	for _, m := range recent {
		geminiRole := "user"
		if m.Role == "assistant" {
			geminiRole = "model"
		}
		contents = append(contents, map[string]any{
			"role": geminiRole,
			"parts": []map[string]string{
				{"text": m.Content},
			},
		})
	}

	contents = append(contents, map[string]any{
		"role": "user",
		"parts": []map[string]string{
			{"text": msg},
		},
	})

	payload := map[string]any{
		"system_instruction": map[string]any{
			"parts": []map[string]string{
				{"text": systemInstruction},
			},
		},
		"contents": contents,
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Gagal memproses request AI"})
	}

	endpoint := fmt.Sprintf(
		"https://generativelanguage.googleapis.com/v1beta/models/gemini-2.5-flash:generateContent?key=%s",
		h.cfg.GeminiAPIKey,
	)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Post(endpoint, "application/json", bytes.NewReader(bodyBytes))
	if err != nil {
		return c.JSON(http.StatusBadGateway, echo.Map{"error": "Gagal menghubungi layanan AI"})
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Gagal membaca respons AI"})
	}

	if resp.StatusCode != http.StatusOK {
		return c.JSON(http.StatusBadGateway, echo.Map{
			"error":  "Layanan AI mengembalikan error",
			"detail": string(respBytes),
		})
	}

	var geminiResp struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}

	if err := json.Unmarshal(respBytes, &geminiResp); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Gagal mengurai respons AI"})
	}

	var reply string
	if len(geminiResp.Candidates) > 0 && len(geminiResp.Candidates[0].Content.Parts) > 0 {
		reply = strings.TrimSpace(geminiResp.Candidates[0].Content.Parts[0].Text)
	}

	if reply == "" {
		return c.JSON(http.StatusBadGateway, echo.Map{"error": "AI tidak mengembalikan balasan"})
	}

	userMsg := models.AIMessage{
		UserID:  userID,
		Role:    "user",
		Content: msg,
	}
	assistantMsg := models.AIMessage{
		UserID:  userID,
		Role:    "assistant",
		Content: reply,
	}

	if err := h.db.Create(&userMsg).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Gagal menyimpan pesan user"})
	}
	if err := h.db.Create(&assistantMsg).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Gagal menyimpan balasan AI"})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"reply": reply,
		"data": echo.Map{
			"user_message":      userMsg,
			"assistant_message": assistantMsg,
		},
	})
}
