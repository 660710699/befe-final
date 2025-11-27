package main

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

var db *sql.DB

// แก้ค่า connStr ให้ตรงกับ PostgreSQL ของตัวเอง
// - host: ส่วนใหญ่ localhost
// - port: ปกติ 5432
// - user: ปกติ postgres (ถ้าไม่เคยเปลี่ยน)
// - password: รหัสผ่าน Postgres ของเรา
// - dbname: ชื่อ database ที่สร้างไว้สำหรับโปรเจกต์นี้
func initDB() {
	connStr := "host=localhost port=5432 user=postgres password=yourpassword dbname=dorm_booking sslmode=disable"

	var err error
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("cannot open db:", err)
	}

	if err := db.Ping(); err != nil {
		log.Fatal("cannot connect db:", err)
	}

	log.Println("✅ Connected to PostgreSQL")
}

// ------------------ USERS DB FUNCTIONS ------------------

// สร้าง user ใหม่ใน DB แล้วคืนค่า id กลับมาเก็บใน u.ID
func dbCreateUser(u *User) error {
	return db.QueryRow(
		`INSERT INTO users (full_name, username, email, phone, password)
         VALUES ($1, $2, $3, $4, $5)
         RETURNING id`,
		u.FullName, u.Username, u.Email, u.Phone, u.Password,
	).Scan(&u.ID)
}

// หา user จาก username
// ถ้าไม่เจอ -> (nil, nil)
// ถ้า error db อื่น ๆ -> (nil, err)
func dbFindUserByUsername(username string) (*User, error) {
	row := db.QueryRow(
		`SELECT id, full_name, username, email, phone, password
         FROM users
         WHERE username = $1`,
		username,
	)

	u := &User{}
	err := row.Scan(&u.ID, &u.FullName, &u.Username, &u.Email, &u.Phone, &u.Password)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return u, nil
}

// หา user จาก id
func dbFindUserByID(id int) (*User, error) {
	row := db.QueryRow(
		`SELECT id, full_name, username, email, phone, password
         FROM users
         WHERE id = $1`,
		id,
	)

	u := &User{}
	err := row.Scan(&u.ID, &u.FullName, &u.Username, &u.Email, &u.Phone, &u.Password)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return u, nil
}
