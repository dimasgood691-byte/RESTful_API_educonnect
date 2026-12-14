package handlers

import (
	"educonnect-api/models"
	"errors"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var errQuizHasResults = errors.New("kuis memiliki hasil pengerjaan siswa")

type QuizHandler struct {
	db *gorm.DB
}

func NewQuizHandler(db *gorm.DB) *QuizHandler {
	return &QuizHandler{db: db}
}

type QuizQuestionInput struct {
	Type        models.QuestionType `json:"type"`
	Question    string              `json:"question"`
	Options     models.StringSlice  `json:"options"`
	Answer      string              `json:"answer"`
	Explanation string              `json:"explanation"`
}

type QuizInput struct {
	Title           string              `json:"title"`
	Subject         string              `json:"subject"`
	DurationMinutes int                 `json:"duration_minutes"`
	XPReward        int                 `json:"xp_reward"`
	Questions       []QuizQuestionInput `json:"questions"`
}

type QuizAnswerSubmission struct {
	QuestionID uuid.UUID `json:"question_id"`
	Answer     string    `json:"answer"`
}

type SubmitQuizRequest struct {
	Answers []QuizAnswerSubmission `json:"answers"`
}

func (h *QuizHandler) GetAll(c echo.Context) error {
	var quizzes []models.Quiz
	query := h.db.Order("created_at DESC")

	subject := strings.TrimSpace(c.QueryParam("subject"))
	if subject != "" {
		query = query.Where("subject ILIKE ?", "%"+subject+"%")
	}

	if err := query.Find(&quizzes).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal mengambil daftar kuis"})
	}

	if subject != "" && len(quizzes) == 0 {
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": "Kuis untuk mata pelajaran tersebut tidak ditemukan",
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"data": quizzes,
	})
}

func (h *QuizHandler) GetByID(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "ID kuis tidak valid"})
	}

	var quiz models.Quiz
	if err := h.db.Preload("Questions").First(&quiz, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Kuis tidak ditemukan"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal mengambil detail kuis"})
	}

	// Sembunyikan kunci jawaban & pembahasan saat diakses oleh student
	role, _ := c.Get("role").(models.Role)
	if role == models.RoleStudent {
		for i := range quiz.Questions {
			quiz.Questions[i].Answer = ""
			quiz.Questions[i].Explanation = ""
		}
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"data": quiz,
	})
}

func (h *QuizHandler) Create(c echo.Context) error {
	var input QuizInput
	if err := c.Bind(&input); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Format request tidak valid"})
	}

	input.Title = strings.TrimSpace(input.Title)
	input.Subject = strings.TrimSpace(input.Subject)
	if input.Title == "" || input.Subject == "" || len(input.Questions) == 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Judul, mata pelajaran, dan minimal 1 pertanyaan wajib diisi",
		})
	}

	if input.DurationMinutes <= 0 {
		input.DurationMinutes = 15
	}
	if input.XPReward <= 0 {
		input.XPReward = 50
	}

	questions := make([]models.QuizQuestion, 0, len(input.Questions))
	for _, q := range input.Questions {
		qType := q.Type
		if qType != models.QuestionMCQ && qType != models.QuestionTF {
			qType = models.QuestionMCQ
		}
		if strings.TrimSpace(q.Question) == "" || strings.TrimSpace(q.Answer) == "" {
			return c.JSON(http.StatusBadRequest, map[string]string{
				"error": "Setiap pertanyaan wajib memiliki teks soal dan kunci jawaban",
			})
		}
		questions = append(questions, models.QuizQuestion{
			Type:        qType,
			Question:    strings.TrimSpace(q.Question),
			Options:     q.Options,
			Answer:      strings.TrimSpace(q.Answer),
			Explanation: strings.TrimSpace(q.Explanation),
		})
	}

	quiz := models.Quiz{
		Title:           input.Title,
		Subject:         input.Subject,
		DurationMinutes: input.DurationMinutes,
		XPReward:        input.XPReward,
		Questions:       questions,
	}

	if err := h.db.Create(&quiz).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal membuat kuis"})
	}

	return c.JSON(http.StatusCreated, map[string]interface{}{
		"message": "Kuis berhasil dibuat",
		"data":    quiz,
	})
}

func (h *QuizHandler) Update(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "ID kuis tidak valid"})
	}

	var quiz models.Quiz
	if err := h.db.First(&quiz, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Kuis tidak ditemukan"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal mencari kuis"})
	}

	var input QuizInput
	if err := c.Bind(&input); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Format request tidak valid"})
	}

	if title := strings.TrimSpace(input.Title); title != "" {
		quiz.Title = title
	}
	if subject := strings.TrimSpace(input.Subject); subject != "" {
		quiz.Subject = subject
	}
	if input.DurationMinutes > 0 {
		quiz.DurationMinutes = input.DurationMinutes
	}
	if input.XPReward > 0 {
		quiz.XPReward = input.XPReward
	}

	if err := h.db.Save(&quiz).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal memperbarui kuis"})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "Kuis berhasil diperbarui",
		"data":    quiz,
	})
}

func (h *QuizHandler) Delete(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "ID kuis tidak valid"})
	}

	err = h.db.Transaction(func(tx *gorm.DB) error {
		var quiz models.Quiz
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&quiz, "id = ?", id).Error; err != nil {
			return err
		}

		var resultCount int64
		if err := tx.Model(&models.QuizResult{}).Where("quiz_id = ?", id).Count(&resultCount).Error; err != nil {
			return err
		}
		if resultCount > 0 {
			return errQuizHasResults
		}

		if err := tx.Where("quiz_id = ?", id).Delete(&models.QuizQuestion{}).Error; err != nil {
			return err
		}
		return tx.Delete(&quiz).Error
	})
	if errors.Is(err, errQuizHasResults) {
		return c.JSON(http.StatusConflict, map[string]string{
			"error": "Kuis tidak dapat dihapus karena sudah memiliki hasil pengerjaan. Riwayat dan nilai siswa tetap disimpan.",
		})
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Kuis tidak ditemukan"})
	}
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal menghapus kuis"})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Kuis berhasil dihapus"})
}

func (h *QuizHandler) Submit(c echo.Context) error {
	quizID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "ID kuis tidak valid"})
	}

	studentID, ok := c.Get("user_id").(uuid.UUID)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "User ID tidak valid"})
	}

	var req SubmitQuizRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Format request tidak valid"})
	}

	var quiz models.Quiz
	if err := h.db.Preload("Questions").First(&quiz, "id = ?", quizID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Kuis tidak ditemukan"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal memuat kuis"})
	}

	if len(quiz.Questions) == 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Kuis belum memiliki pertanyaan"})
	}

	answerMap := make(map[uuid.UUID]string, len(req.Answers))
	for _, ans := range req.Answers {
		answerMap[ans.QuestionID] = strings.TrimSpace(ans.Answer)
	}

	correctCount := 0
	for _, q := range quiz.Questions {
		submitted := answerMap[q.ID]
		if strings.EqualFold(submitted, strings.TrimSpace(q.Answer)) {
			correctCount++
		}
	}

	totalQuestions := len(quiz.Questions)
	score := (float64(correctCount) / float64(totalQuestions)) * 100.0
	score = math.Round(score*100) / 100
	xpEarned := int(math.Round((score / 100.0) * float64(quiz.XPReward)))

	var result models.QuizResult
	var updatedUser models.User

	err = h.db.Transaction(func(tx *gorm.DB) error {
		result = models.QuizResult{
			QuizID:      quiz.ID,
			StudentID:   studentID,
			Score:       score,
			XPEarned:    xpEarned,
			CompletedAt: time.Now(),
		}
		if err := tx.Create(&result).Error; err != nil {
			return err
		}

		if err := tx.First(&updatedUser, "id = ?", studentID).Error; err != nil {
			return err
		}

		updatedUser.XP += xpEarned
		updatedUser.Level = (updatedUser.XP / 100) + 1

		return tx.Save(&updatedUser).Error
	})

	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal menyimpan hasil kuis"})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message":         "Kuis selesai dikerjakan",
		"result":          result,
		"correct_answers": correctCount,
		"total_questions": totalQuestions,
		"current_xp":      updatedUser.XP,
		"current_level":   updatedUser.Level,
	})
}
