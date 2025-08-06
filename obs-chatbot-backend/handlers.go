package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)


func handleLogin(c *gin.Context) {
	var req struct {
		StudentNumber string `json:"student_number"`
		Password      string `json:"password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Öğrenci numarası ve şifre gerekli"})
		return
	}

	
	log.Println("=============================================")
	log.Printf("Gelen İstek: Öğrenci No: %s", req.StudentNumber)
	log.Printf("Gelen İstek: Şifre: %s", req.Password)


	var storedHash string
	err := db.QueryRow("SELECT password_hash FROM students WHERE student_number = ?", req.StudentNumber).Scan(&storedHash)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Geçersiz öğrenci numarası veya şifre"})
		return
	}


	log.Printf("Veritabanından Gelen Hash: %s", storedHash)

	err = bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(req.Password))
	if err != nil {
		log.Printf("!!! HASH KARŞILAŞTIRMA HATASI: %v", err)
		log.Println("=============================================")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Geçersiz öğrenci numarası veya şifre"})
		return
	}

	log.Println(">>> HASH KARŞILAŞTIRMASI BAŞARILI!")
	log.Println("=============================================")
	


	token, err := GenerateJWT(req.StudentNumber)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Token oluşturulamadı"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": token})
}


func handleQuery(projectID string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Message string `json:"message"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Geçersiz istek formatı"})
			return
		}

		studentNumber, exists := c.Get("studentNumber")
		if !exists {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Oturum bilgisi bulunamadı"})
			return
		}

		sessionID := uuid.New().String()
		intent, err := DetectIntentText(projectID, sessionID, req.Message, "tr")
		if err != nil {
			log.Printf("Dialogflow hatası: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Asistan ile iletişim kurulamadı."})
			return
		}

		log.Printf("Algılanan Niyet: %s, Öğrenci: %s", intent, studentNumber.(string))

		var responseHTML string
		switch intent {
		case "get_tuition":
			responseHTML = getTuitionFeeResponse(studentNumber.(string))
		case "get_grades":
			responseHTML = getGradesResponse(studentNumber.(string))
		case "get_advisor":
			responseHTML = getAdvisorResponse(studentNumber.(string))
		case "get_exam_results":
			responseHTML = getExamResultsResponse(studentNumber.(string))
		case "get_academic_calendar":
			responseHTML = getAcademicCalendarResponse()
		default:
			responseHTML = "Üzgünüm, bu isteği anlayamadım."
		}

		c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(responseHTML))
	}
}



func getTuitionFeeResponse(studentNumber string) string {
	var fee TuitionFee
	var studentID int
	err := db.QueryRow("SELECT id FROM students WHERE student_number = ?", studentNumber).Scan(&studentID)
	if err != nil { return "Sistemde böyle bir öğrenci bulunamadı." }
	query := "SELECT amount, due_date, term FROM tuition_fees WHERE student_id = ? AND paid = false LIMIT 1"
	err = db.QueryRow(query, studentID).Scan(&fee.Amount, &fee.DueDate, &fee.Term)
	if err != nil {
		if err == sql.ErrNoRows { return "Ödenmemiş harç borcunuz bulunmamaktadır." }
		log.Printf("Borç sorgulanırken hata: %v", err)
		return "Borç bilgisi alınırken bir hata oluştu."
	}
	dueDate := fee.DueDate.Format("02.01.2006")
	return fmt.Sprintf("<b>%s</b> dönemi için <b>%.2f TL</b> harç borcunuz bulunmaktadır. Son ödeme tarihi: <b>%s</b>.", fee.Term, fee.Amount, dueDate)
}

func getGradesResponse(studentNumber string) string {
	query := `SELECT c.course_name, g.term, g.final_grade FROM grades g JOIN students s ON g.student_id = s.id JOIN courses c ON g.course_id = c.id WHERE s.student_number = ?`
	rows, err := db.Query(query, studentNumber)
	if err != nil { log.Printf("Notlar sorgulanırken hata: %v", err); return "Not bilgileri alınırken bir hata oluştu." }
	defer rows.Close()
	var grades []Grade
	for rows.Next() {
		var grade Grade
		if err := rows.Scan(&grade.CourseName, &grade.Term, &grade.FinalGrade); err != nil { log.Printf("Not satırı okunurken hata: %v", err); continue }
		grades = append(grades, grade)
	}
	if len(grades) == 0 { return "Sistemde kayıtlı notunuz bulunmamaktadır." }
	response := "İşte genel notların:<br><ul class='list-disc list-inside mt-2 space-y-1.5'>"
	for _, grade := range grades {
		response += fmt.Sprintf("<li><b>%s (%s):</b> %s</li>", grade.CourseName, grade.Term, grade.FinalGrade)
	}
	response += "</ul>"
	return response
}

func getAdvisorResponse(studentNumber string) string {
    query := `SELECT a.title, a.first_name, a.last_name FROM advisors a JOIN students s ON a.id = s.advisor_id WHERE s.student_number = ?`
    var advisor Advisor
    err := db.QueryRow(query, studentNumber).Scan(&advisor.Title, &advisor.FirstName, &advisor.LastName)
    if err != nil { log.Printf("Danışman sorgulanırken hata: %v", err); return "Danışman bilgisi bulunamadı." }
    return fmt.Sprintf("Danışmanınız: <b>%s %s %s</b>.", advisor.Title, advisor.FirstName, advisor.LastName)
}

func getExamResultsResponse(studentNumber string) string {
    query := `SELECT c.course_name, er.exam_type, er.grade, er.term FROM exam_results er JOIN students s ON er.student_id = s.id JOIN courses c ON er.course_id = c.id WHERE s.student_number = ?`
    rows, err := db.Query(query, studentNumber)
    if err != nil { log.Printf("Sınav sonuçları sorgulanırken hata: %v", err); return "Sınav sonuçları alınamadı." }
    defer rows.Close()
    var results []ExamResult
    for rows.Next() {
        var result ExamResult
        if err := rows.Scan(&result.CourseName, &result.ExamType, &result.Grade, &result.Term); err != nil { log.Printf("Sınav sonucu satırı okunurken hata: %v", err); continue }
        results = append(results, result)
    }
    if len(results) == 0 { return "Sistemde kayıtlı sınav sonucunuz bulunmamaktadır." }
    response := "İşte sınav sonuçların:<br><ul class='list-disc list-inside mt-2 space-y-1.5'>"
    for _, result := range results {
        response += fmt.Sprintf("<li><b>%s / %s (%s):</b> %d</li>", result.CourseName, result.ExamType, result.Term, result.Grade)
    }
    response += "</ul>"
    return response
}

func getAcademicCalendarResponse() string {
    rows, err := db.Query("SELECT event, start_date, term FROM academic_calendar ORDER BY start_date")
    if err != nil { log.Printf("Akademik takvim sorgulanırken hata: %v", err); return "Akademik takvim verileri alınamadı." }
    defer rows.Close()
    var events []AcademicCalendarEvent
    for rows.Next() {
        var event AcademicCalendarEvent
        var startDate sql.NullTime
        if err := rows.Scan(&event.Event, &startDate, &event.Term); err != nil { log.Printf("Takvim satırı okunurken hata: %v", err); continue }
        if startDate.Valid { event.StartDate = &startDate.Time }
        events = append(events, event)
    }
    response := "Akademik takvim:<br><ul class='list-disc list-inside mt-2 space-y-1.5'>"
    for _, event := range events {
        dateStr := ""
        if event.StartDate != nil { dateStr = event.StartDate.Format("02.01.2006") }
        response += fmt.Sprintf("<li><b>%s (%s):</b> %s</li>", event.Event, event.Term, dateStr)
    }
    response += "</ul>"
    return response
}
