package main

import (
	"encoding/json"
	"net/http"
	"time"
)

// -------- bookings (user) --------

type createBookingRequest struct {
	Building   string `json:"building"`
	People     int    `json:"people"`
	MoveInDate string `json:"moveInDate"`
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

	var req createBookingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	if req.Building == "" || req.MoveInDate == "" || req.People <= 0 {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "missing fields"})
		return
	}

	bookingsMu.Lock()
	b := Booking{
		ID:         nextBookingID,
		UserID:     u.ID,
		Name:       u.FullName,
		Building:   req.Building,
		People:     req.People,
		MoveInDate: req.MoveInDate,
		Status:     "pending",
		Phone:      u.Phone,
		Email:      u.Email,
		CreatedAt:  time.Now(),
	}
	nextBookingID++
	bookings = append(bookings, b)
	bookingsMu.Unlock()

	respondJSON(w, http.StatusCreated, b)
}

func listMyBookings(w http.ResponseWriter, r *http.Request) {
	u, ok := requireAuth(w, r)
	if !ok {
		return
	}

	bookingsMu.Lock()
	defer bookingsMu.Unlock()

	var my []Booking
	for _, b := range bookings {
		if b.UserID == u.ID {
			my = append(my, b)
		}
	}
	respondJSON(w, http.StatusOK, my)
}
