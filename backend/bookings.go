package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type createBookingRequest struct {
	Building    string `json:"building"`
	People      int    `json:"people"`
	MoveInDate  string `json:"moveInDate"`
	Guest2Name  string `json:"guest2Name"`
	Guest2Phone string `json:"guest2Phone"`
	Guest2Email string `json:"guest2Email"`
}

func handleBookings(w http.ResponseWriter, r *http.Request) {
	enableCORS(w, r)
	if r.Method == http.MethodOptions {
		return
	}

	switch r.Method {
	case http.MethodPost:
		createBooking(w, r)
	case http.MethodGet:
		listMyBookings(w, r)
	default:
		respondJSON(w, http.StatusMethodNotAllowed, nil)
	}
}

func createBooking(w http.ResponseWriter, r *http.Request) {
	u, ok := requireAuth(w, r) // <-- เราได้ข้อมูล User จากตรงนี้ (u)
	if !ok {
		return
	}

	// ... (ส่วน decode json เหมือนเดิม) ...
	var req createBookingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}

	hasBooking, err := dbHasActiveBooking(u.ID)
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "db check error"})
		return
	}
	if hasBooking {
		// ถ้ามี Booking ค้างอยู่ ให้ส่ง Error กลับไปเลย
		respondJSON(w, http.StatusConflict, map[string]string{
			"error": "คุณมีการจองที่รออนุมัติอยู่แล้ว ไม่สามารถจองซ้ำได้",
		})
		return
	}

	// สร้าง Object Booking
	b := Booking{
		UserID:     u.ID,
		Building:   req.Building,
		People:     req.People,
		MoveInDate: req.MoveInDate,
		Status:     "pending",
		CreatedAt:  time.Now(),

		// ✅ เพิ่มตรงนี้: เอาข้อมูล User ปัจจุบัน มาใส่เป็น Guest 1
		Guest1Name:  u.FullName,
		Guest1Phone: u.Phone,
		Guest1Email: u.Email,

		// Guest 2 รับมาจาก Frontend
		Guest2Name:  req.Guest2Name,
		Guest2Phone: req.Guest2Phone,
		Guest2Email: req.Guest2Email,
	}

	fmt.Println("👉 กำลังบันทึก Booking (Guest1 + Guest2)...")

	if err := dbCreateBooking(&b); err != nil {
		fmt.Println("❌ Error:", err)
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "db error"})
		return
	}

	respondJSON(w, http.StatusCreated, b)
}

func listMyBookings(w http.ResponseWriter, r *http.Request) {
	u, ok := requireAuth(w, r)
	if !ok {
		return
	}

	// เรียกฟังก์ชันจาก db.go เพื่อดึงข้อมูลจริง
	myBookings, err := dbListBookingsByUserID(u.ID)
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	respondJSON(w, http.StatusOK, myBookings)
}
