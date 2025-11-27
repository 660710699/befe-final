package main

import (
	"fmt"
	"net/http"
)

func main() {
	// เชื่อมต่อ DB
	initDB()

	// routes
	http.HandleFunc("/api/register", handleRegister)
	http.HandleFunc("/api/login", handleLogin)
	http.HandleFunc("/api/logout", handleLogout)
	http.HandleFunc("/api/profile", handleProfile)

	http.HandleFunc("/api/bookings", handleBookings)

	fmt.Println("Backend running on http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		panic(err)
	}
}
