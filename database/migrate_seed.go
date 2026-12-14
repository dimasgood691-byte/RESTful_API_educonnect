// automigrate dan seed data awal untuk EduConnect API
package database

import (
	"educonnect-api/models"
	"log"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func MigrateAndSeed(db *gorm.DB) error {
	err := db.AutoMigrate(
		&models.User{},
		&models.LoginEvent{},
		&models.Material{},
		&models.Assignment{},
		&models.AssignmentSubmission{},
		&models.Quiz{},
		&models.QuizQuestion{},
		&models.QuizResult{},
		&models.Schedule{},
		&models.Grade{},
		&models.ForumThread{},
		&models.ForumReply{},
		&models.Announcement{},
		&models.CalendarEvent{},
		&models.AIMessage{},
	)
	if err != nil {
		return err
	}
	log.Println("Migrasi tabel GORM selesai")

	return seedData(db)
}

func seedData(db *gorm.DB) error {
	var userCount int64
	db.Model(&models.User{}).Count(&userCount)
	if userCount > 0 {
		log.Println("Data awal sudah ada, melewati seeding")
		return nil
	}

	hashPass := func(plain string) string {
		b, _ := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
		return string(b)
	}

	admin := models.User{
		Name:       "Admin EduConnect",
		Email:      "admin@educonnect.sch.id",
		Password:   hashPass("Password123!"),
		Role:       models.RoleAdmin,
		Department: "Tata Usaha",
		Status:     "active",
	}
	teacher := models.User{
		Name:       "Budi Santoso, S.Pd.",
		Email:      "budi.guru@educonnect.sch.id",
		Password:   hashPass("Password123!"),
		Role:       models.RoleTeacher,
		NIP:        "198504122010011002",
		Subject:    "Matematika",
		Department: "MIPA",
		Status:     "active",
	}
	student := models.User{
		Name:     "Rina Amelia",
		Email:    "rina.siswa@educonnect.sch.id",
		Password: hashPass("Password123!"),
		Role:     models.RoleStudent,
		Class:    "XI IPA 1",
		NISN:     "0081234567",
		XP:       120,
		Level:    2,
		Status:   "active",
	}

	if err := db.Create(&admin).Error; err != nil {
		return err
	}
	if err := db.Create(&teacher).Error; err != nil {
		return err
	}
	if err := db.Create(&student).Error; err != nil {
		return err
	}

	// Materi awal
	material := models.Material{
		Title:       "Fungsi Kuadrat & Grafiknya",
		Subject:     "Matematika",
		TeacherID:   teacher.ID,
		FileURL:     "https://storage.example.com/materials/fungsi-kuadrat.pdf",
		Description: "Ringkasan konsep persamaan kuadrat, diskriminan, dan titik puncak.",
	}
	db.Create(&material)

	// Tugas awal
	assignment := models.Assignment{
		Title:       "Latihan Soal Fungsi Kuadrat (Bagian 1)",
		Subject:     "Matematika",
		DueDate:     time.Now().Add(72 * time.Hour),
		Points:      100,
		Description: "Kerjakan soal nomor 1 sampai 5 di buku tugas lalu upload hasil scan/foto.",
	}
	db.Create(&assignment)

	// Kuis awal + soal
	quiz := models.Quiz{
		Title:           "Kuis Kilat Aljabar",
		Subject:         "Matematika",
		DurationMinutes: 10,
		XPReward:        75,
		Questions: []models.QuizQuestion{
			{
				Type:        models.QuestionMCQ,
				Question:    "Jika f(x) = 2x + 3, berapakah nilai f(4)?",
				Options:     models.StringSlice{"9", "10", "11", "12"},
				Answer:      "11",
				Explanation: "f(4) = 2(4) + 3 = 8 + 3 = 11.",
			},
			{
				Type:        models.QuestionTF,
				Question:    "Grafik fungsi kuadrat dengan koefisien x^2 positif terbuka ke atas.",
				Options:     models.StringSlice{"True", "False"},
				Answer:      "True",
				Explanation: "Jika a > 0 pada ax^2 + bx + c, parabola terbuka ke atas.",
			},
		},
	}
	db.Create(&quiz)

	// Jadwal pelajaran
	schedules := []models.Schedule{
		{
			Day:     "Senin",
			Time:    "07:30 - 09:00",
			Subject: "Matematika",
			Teacher: teacher.Name,
			Room:    "R.201",
			Class:   "XI IPA 1",
		},
	}
	db.Create(&schedules)

	// Nilai awal
	grade := models.Grade{
		StudentID: student.ID,
		Subject:   "Matematika",
		Category:  "Tugas",
		Score:     88,
		MaxScore:  100,
		Date:      time.Now().Add(-48 * time.Hour),
	}
	db.Create(&grade)

	// Forum & Pengumuman
	thread := models.ForumThread{
		Title:        "Tips memahami nilai maksimum fungsi kuadrat?",
		AuthorID:     student.ID,
		Category:     "Matematika",
		Content:      "Halo teman-teman dan Pak Budi, saya sering keliru menentukan xpuncak saat nilai a negatif.",
		RepliesCount: 1,
	}
	db.Create(&thread)

	reply := models.ForumReply{
		ThreadID: thread.ID,
		AuthorID: teacher.ID,
		Content:  "Gunakan rumus x_p = -b / (2a), lalu substitusikan hasilnya ke fungsi awal y_p = f(x_p).",
	}
	db.Create(&reply)

	announcement := models.Announcement{
		Title:      "Selamat Datang di Portal EduConnect",
		Content:    "Cek jadwal kelas, materi terbaru, serta kuis mingguan untuk mengumpulkan XP.",
		AuthorID:   admin.ID,
		TargetRole: "all",
	}
	db.Create(&announcement)

	log.Println("Seeder data awal EduConnect berhasil dijalankan")
	return nil
}
