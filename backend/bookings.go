package main

import (
	"encoding/json"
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
	u, ok := requireAuth(w, r)
	if !ok {
		return
	}

	// Decode JSON ...
	var req createBookingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}

	// -----------------------------------------------------
	// 🛡️ เช็คความถูกต้องของข้อมูล (Validation Rules)
	// -----------------------------------------------------

	// 1. เช็คว่า Guest 1 ซ้ำกับ Guest 2 ในใบเดียวกันหรือไม่?
	// (เฉพาะกรณีจอง 2 คน)
	if req.People == 2 {
		if u.FullName == req.Guest2Name {
			respondJSON(w, http.StatusBadRequest, map[string]string{
				"error": "ไม่สามารถระบุชื่อรูมเมทเป็นตัวเองได้",
			})
			return
		}
	}

	// 2. เช็คว่า Guest 1 (คนจอง) มีการจองค้างใน Database ไหม?
	hasBooking, err := dbHasActiveBooking(u.ID)
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "db check error"})
		return
	}
	if hasBooking {
		respondJSON(w, http.StatusConflict, map[string]string{
			"error": "คุณมีการจองที่รออนุมัติอยู่แล้ว",
		})
		return
	}

	// 3. เช็คว่า Guest 2 (รูมเมท) มีการจองค้างใน Database ไหม?
	// (เฉพาะกรณีจอง 2 คน)
	if req.People == 2 {
		guest2Booked, err := dbIsNameAlreadyBooked(req.Guest2Name)
		if err != nil {
			respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "db check guest2 error"})
			return
		}
		if guest2Booked {
			respondJSON(w, http.StatusConflict, map[string]string{
				"error": "เพื่อนที่คุณเลือก (" + req.Guest2Name + ") มีการจองห้องพักอยู่แล้ว",
			})
			return
		}
	}

	// -----------------------------------------------------
	// ✅ ถ้าผ่านทุกด่าน ก็สร้าง Booking ตามเดิม
	// -----------------------------------------------------
	b := Booking{
		UserID:     u.ID,
		Building:   req.Building,
		People:     req.People,
		MoveInDate: req.MoveInDate,
		Status:     "pending",
		CreatedAt:  time.Now(),

		Guest1Name:  u.FullName,
		Guest1Phone: u.Phone,
		Guest1Email: u.Email,

		Guest2Name:  req.Guest2Name,
		Guest2Phone: req.Guest2Phone,
		Guest2Email: req.Guest2Email,
	}

	// ... (เรียก dbCreateBooking และ return response เหมือนเดิม) ...
	if err := dbCreateBooking(&b); err != nil {
		// ... Error handling ...
		return
	}
	// ... Success response ...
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
