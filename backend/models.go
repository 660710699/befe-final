package main

import (
	"sync"
	"time"
)

type User struct {
	ID       int    `json:"id"`
	FullName string `json:"fullName"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Password string `json:"-"` // ไม่ส่งกลับ client
}

type Booking struct {
	ID         int       `json:"id"`
	UserID     int       `json:"userId"`
	Name       string    `json:"name"`
	Building   string    `json:"building"`   // A / B
	People     int       `json:"people"`     // จำนวนคน
	MoveInDate string    `json:"moveInDate"` // yyyy-mm-dd
	Status     string    `json:"status"`     // pending / approved / rejected
	Phone      string    `json:"phone"`
	Email      string    `json:"email"`
	CreatedAt  time.Time `json:"createdAt"`
}

var (
	bookingsMu    sync.Mutex
	sessionsMu    sync.Mutex
	bookings      = []Booking{}
	sessions      = map[string]int{} // session_id -> userID
	nextBookingID = 1
)
