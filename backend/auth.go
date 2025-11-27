package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
)

// -------- session / user utilities --------

func randString(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return ""
	}
	return hex.EncodeToString(b)
}

func findUserByUsername(username string) (*User, bool) {
	u, err := dbFindUserByUsername(username)
	if err != nil || u == nil {
		return nil, false
	}
	return u, true
}

func findUserByID(id int) (*User, bool) {
	u, err := dbFindUserByID(id)
	if err != nil || u == nil {
		return nil, false
	}
	return u, true
}

func getUserFromSession(r *http.Request) (*User, bool) {
	c, err := r.Cookie("session_id")
	if err != nil || c.Value == "" {
		return nil, false
	}

	sessionID := c.Value

	sessionsMu.Lock()
	userID, ok := sessions[sessionID]
	sessionsMu.Unlock()
	if !ok {
		return nil, false
	}

	return findUserByID(userID)
}

func createSession(w http.ResponseWriter, userID int) {
	sessionID := randString(16)

	sessionsMu.Lock()
	sessions[sessionID] = userID
	sessionsMu.Unlock()

	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    sessionID,
		Path:     "/",
		HttpOnly: true,
		// Secure:   true, // เปิดเวลาใช้ https
		SameSite: http.SameSiteLaxMode,
	})
}

func destroySession(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie("session_id")
	if err == nil {
		sessionsMu.Lock()
		delete(sessions, c.Value)
		sessionsMu.Unlock()
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
	})
}

func requireAuth(w http.ResponseWriter, r *http.Request) (*User, bool) {
	user, ok := getUserFromSession(r)
	if !ok {
		respondJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "unauthorized",
		})
	}
	return user, ok
}

// -------------- handlers: auth --------------

type registerRequest struct {
	FullName string `json:"fullName"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Password string `json:"password"`
}

func handleRegister(w http.ResponseWriter, r *http.Request) {
	enableCORS(w, r)
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodPost {
		respondJSON(w, http.StatusMethodNotAllowed, nil)
		return
	}

	var req registerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}

	if req.Username == "" || req.Password == "" {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "username and password are required"})
		return
	}

	// เช็ค username ซ้ำ
	if u, _ := dbFindUserByUsername(req.Username); u != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "username already exists"})
		return
	}

	u := &User{
		FullName: req.FullName,
		Username: req.Username,
		Email:    req.Email,
		Phone:    req.Phone,
		Password: req.Password, // โปรจริงใช้ bcrypt
	}

	if err := dbCreateUser(u); err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "cannot create user"})
		return
	}

	respondJSON(w, http.StatusCreated, map[string]interface{}{
		"message": "registered",
		"user": map[string]interface{}{
			"id":       u.ID,
			"fullName": u.FullName,
			"username": u.Username,
			"email":    u.Email,
			"phone":    u.Phone,
		},
	})
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func handleLogin(w http.ResponseWriter, r *http.Request) {
	enableCORS(w, r)
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodPost {
		respondJSON(w, http.StatusMethodNotAllowed, nil)
		return
	}

	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}

	u, ok := findUserByUsername(req.Username)
	if !ok || u.Password != req.Password {
		respondJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid username or password"})
		return
	}

	createSession(w, u.ID)

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"message": "logged in",
		"user": map[string]interface{}{
			"id":       u.ID,
			"fullName": u.FullName,
			"username": u.Username,
			"email":    u.Email,
			"phone":    u.Phone,
		},
	})
}

func handleLogout(w http.ResponseWriter, r *http.Request) {
	enableCORS(w, r)
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodPost {
		respondJSON(w, http.StatusMethodNotAllowed, nil)
		return
	}
	destroySession(w, r)
	respondJSON(w, http.StatusOK, map[string]string{"message": "logged out"})
}

func handleProfile(w http.ResponseWriter, r *http.Request) {
	enableCORS(w, r)
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodGet {
		respondJSON(w, http.StatusMethodNotAllowed, nil)
		return
	}

	u, ok := requireAuth(w, r)
	if !ok {
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"id":       u.ID,
		"fullName": u.FullName,
		"username": u.Username,
		"email":    u.Email,
		"phone":    u.Phone,
	})
}
