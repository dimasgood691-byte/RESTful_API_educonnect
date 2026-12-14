// models/table untuk EduConnect API
package models

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type Role string

const (
	RoleStudent Role = "student"
	RoleTeacher Role = "teacher"
	RoleAdmin   Role = "admin"
)

type SubmissionStatus string

const (
	StatusBelum     SubmissionStatus = "Belum"
	StatusSudah     SubmissionStatus = "Sudah"
	StatusTerlambat SubmissionStatus = "Terlambat"
)

type QuestionType string

const (
	QuestionMCQ QuestionType = "mcq"
	QuestionTF  QuestionType = "tf"
)

type User struct {
	BaseUUIDModel
	Name       string `gorm:"size:120;not null" json:"name"`
	Email      string `gorm:"size:150;uniqueIndex;not null" json:"email"`
	Password   string `gorm:"not null" json:"-"`
	Role       Role   `gorm:"size:20;not null;default:'student'" json:"role"`
	Class      string `gorm:"size:50" json:"class,omitempty"`
	NISN       string `gorm:"size:30;index" json:"nisn,omitempty"`
	NIP        string `gorm:"size:30;index" json:"nip,omitempty"`
	Subject    string `gorm:"size:100" json:"subject,omitempty"`
	Department string `gorm:"size:100" json:"department,omitempty"`
	XP         int    `gorm:"default:0" json:"xp"`
	Level      int    `gorm:"default:1" json:"level"`
	Status     string `gorm:"size:30;default:'active'" json:"status"`
}

type LoginEvent struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	UserID    uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	CreatedAt time.Time `gorm:"not null;index" json:"created_at"`
}

func (event *LoginEvent) BeforeCreate(tx *gorm.DB) error {
	if event.ID == uuid.Nil {
		event.ID = uuid.New()
	}
	return nil
}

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
	var users []User
	query := h.DB.Order("created_at DESC")

	if role := strings.TrimSpace(c.QueryParam("role")); role != "" && role != "all" {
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

	role := strings.TrimSpace(strings.ToLower(req.Role))
	if role == "" {
		role = "student"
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

	parsedRole := Role(strings.TrimSpace(strings.ToLower(req.Role)))
	switch parsedRole {
	case RoleStudent, RoleTeacher, RoleAdmin:
	case "":
		parsedRole = RoleStudent
	default:
		return c.JSON(http.StatusBadRequest, echo.Map{
			"error": "Role harus berupa student, teacher, atau admin",
		})
	}

	// Nilai aman untuk kolom opsional per role agar tidak melanggar NOT NULL bila belum nullable
	nisn := strings.TrimSpace(req.NISN)
	nip := strings.TrimSpace(req.NIP)
	department := strings.TrimSpace(req.Department)

	if parsedRole == RoleStudent && nip == "" {
		nip = "-"
	}
	if parsedRole != RoleStudent && nisn == "" {
		nisn = "-"
	}
	if department == "" {
		department = "-"
	}

	user := User{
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

type Material struct {
	BaseUUIDModel
	Title       string    `gorm:"size:200;not null" json:"title"`
	Subject     string    `gorm:"size:100;not null;index" json:"subject"`
	TeacherID   uuid.UUID `gorm:"type:uuid;not null;index" json:"teacher_id"`
	Teacher     *User     `gorm:"foreignKey:TeacherID" json:"teacher,omitempty"`
	FileURL     string    `gorm:"size:500" json:"file_url"`
	Description string    `gorm:"type:text" json:"description"`
}

type Assignment struct {
	BaseUUIDModel
	Title       string    `gorm:"size:200;not null" json:"title"`
	Subject     string    `gorm:"size:100;not null;index" json:"subject"`
	DueDate     time.Time `gorm:"not null;index" json:"due_date"`
	Points      int       `gorm:"not null;default:100" json:"points"`
	Description string    `gorm:"type:text" json:"description"`
}

type AssignmentSubmission struct {
	BaseUUIDModel
	AssignmentID uuid.UUID        `gorm:"type:uuid;not null;uniqueIndex:idx_assign_student" json:"assignment_id"`
	Assignment   *Assignment      `gorm:"foreignKey:AssignmentID" json:"assignment,omitempty"`
	StudentID    uuid.UUID        `gorm:"type:uuid;not null;uniqueIndex:idx_assign_student" json:"student_id"`
	Student      *User            `gorm:"foreignKey:StudentID" json:"student,omitempty"`
	FileURL      string           `gorm:"size:500;not null" json:"file_url"`
	Status       SubmissionStatus `gorm:"size:20;not null;default:'Belum'" json:"status"`
	Score        *float64         `json:"score"`
	SubmittedAt  *time.Time       `json:"submitted_at"`
}

type Quiz struct {
	BaseUUIDModel
	Title           string         `gorm:"size:200;not null" json:"title"`
	Subject         string         `gorm:"size:100;not null;index" json:"subject"`
	DurationMinutes int            `gorm:"not null;default:15" json:"duration_minutes"`
	XPReward        int            `gorm:"not null;default:50" json:"xp_reward"`
	Questions       []QuizQuestion `gorm:"foreignKey:QuizID;constraint:OnDelete:CASCADE" json:"questions,omitempty"`
}

type QuizQuestion struct {
	BaseUUIDModel
	QuizID      uuid.UUID    `gorm:"type:uuid;not null;index" json:"quiz_id"`
	Type        QuestionType `gorm:"size:10;not null;default:'mcq'" json:"type"`
	Question    string       `gorm:"type:text;not null" json:"question"`
	Options     StringSlice  `gorm:"type:jsonb;not null" json:"options"`
	Answer      string       `gorm:"size:255;not null" json:"answer,omitempty"`
	Explanation string       `gorm:"type:text" json:"explanation,omitempty"`
}

type QuizResult struct {
	BaseUUIDModel
	QuizID      uuid.UUID `gorm:"type:uuid;not null;index" json:"quiz_id"`
	Quiz        *Quiz     `gorm:"foreignKey:QuizID" json:"quiz,omitempty"`
	StudentID   uuid.UUID `gorm:"type:uuid;not null;index" json:"student_id"`
	Student     *User     `gorm:"foreignKey:StudentID" json:"student,omitempty"`
	Score       float64   `gorm:"not null" json:"score"`
	XPEarned    int       `gorm:"not null;default:0" json:"xp_earned"`
	CompletedAt time.Time `gorm:"not null" json:"completed_at"`
}

type Schedule struct {
	BaseUUIDModel
	Day     string `gorm:"size:20;not null;index" json:"day"`
	Time    string `gorm:"size:40;not null" json:"time"`
	Subject string `gorm:"size:100;not null" json:"subject"`
	Teacher string `gorm:"size:120;not null" json:"teacher"`
	Room    string `gorm:"size:50;not null" json:"room"`
	Class   string `gorm:"size:50;not null;index" json:"class"`
}

type Grade struct {
	BaseUUIDModel
	StudentID              uuid.UUID  `gorm:"type:uuid;not null;index" json:"student_id"`
	Student                *User      `gorm:"foreignKey:StudentID" json:"student,omitempty"`
	AssignmentSubmissionID *uuid.UUID `gorm:"type:uuid;uniqueIndex" json:"assignment_submission_id,omitempty"`
	Subject                string     `gorm:"size:100;not null;index" json:"subject"`
	Category               string     `gorm:"size:50;not null" json:"category"`
	Score                  float64    `gorm:"not null" json:"score"`
	MaxScore               float64    `gorm:"not null;default:100" json:"max_score"`
	Date                   time.Time  `gorm:"not null" json:"date"`
}

type ForumThread struct {
	BaseUUIDModel
	Title        string       `gorm:"size:250;not null" json:"title"`
	AuthorID     uuid.UUID    `gorm:"type:uuid;not null;index" json:"author_id"`
	Author       *User        `gorm:"foreignKey:AuthorID" json:"author,omitempty"`
	Category     string       `gorm:"size:80;not null;index" json:"category"`
	Content      string       `gorm:"type:text;not null" json:"content"`
	RepliesCount int          `gorm:"default:0" json:"replies_count"`
	Replies      []ForumReply `gorm:"foreignKey:ThreadID;constraint:OnDelete:CASCADE" json:"replies,omitempty"`
}

type ForumReply struct {
	BaseUUIDModel
	ThreadID uuid.UUID `gorm:"type:uuid;not null;index" json:"thread_id"`
	AuthorID uuid.UUID `gorm:"type:uuid;not null;index" json:"author_id"`
	Author   *User     `gorm:"foreignKey:AuthorID" json:"author,omitempty"`
	Content  string    `gorm:"type:text;not null" json:"content"`
}

type Announcement struct {
	BaseUUIDModel
	Title      string    `gorm:"size:200;not null" json:"title"`
	Content    string    `gorm:"type:text;not null" json:"content"`
	AuthorID   uuid.UUID `gorm:"type:uuid;not null;index" json:"author_id"`
	Author     *User     `gorm:"foreignKey:AuthorID" json:"author,omitempty"`
	TargetRole string    `gorm:"size:30;not null;default:'all'" json:"target_role"` // all, student, teacher
}

type CalendarEvent struct {
	ID          uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	Title       string         `gorm:"type:varchar(200);not null" json:"title"`
	Description string         `gorm:"type:text" json:"description"`
	Category    string         `gorm:"type:varchar(50);default:'academic'" json:"category"`
	StartDate   time.Time      `gorm:"not null" json:"start_date"`
	EndDate     *time.Time     `json:"end_date,omitempty"`
	ClassName   string         `gorm:"type:varchar(50)" json:"class_name,omitempty"`
	CreatedBy   uuid.UUID      `gorm:"type:uuid;not null" json:"created_by"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

func (c *CalendarEvent) BeforeCreate(tx *gorm.DB) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	return nil
}

type AIMessage struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	UserID    uuid.UUID `gorm:"type:uuid;index;not null" json:"user_id"`
	Role      string    `gorm:"type:varchar(20);not null" json:"role"`
	Content   string    `gorm:"type:text;not null" json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

func (m *AIMessage) BeforeCreate(tx *gorm.DB) error {
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}
	return nil
}
