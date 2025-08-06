package main

import "time"


type TuitionFee struct {
	ID      int       `json:"id"`
	Amount  float64   `json:"amount"`
	DueDate time.Time `json:"due_date"`
	Term    string    `json:"term"`
	Paid    bool      `json:"paid"`
}


type AcademicCalendarEvent struct {
	ID        int        `json:"id,omitempty"` //id null ise json çıktısına dahil edilmeyecek
	Event     string     `json:"event"`
	StartDate *time.Time `json:"start_date,omitempty"` //optional
	EndDate   *time.Time `json:"end_date,omitempty"`
	Term      string     `json:"term"`
}


type Grade struct {
	CourseName string `json:"course_name"`
	Term       string `json:"term"`
	FinalGrade string `json:"final_grade"`
}


type Advisor struct {
	Title     string `json:"title"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}


type ExamResult struct {
	CourseName string `json:"course_name"`
	ExamType   string `json:"exam_type"`
	Grade      int    `json:"grade"`
	Term       string `json:"term"`
}