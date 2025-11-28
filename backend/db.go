package main

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

var db *sql.DB

func initDB() {
	// เช็ค Password ให้ตรงกับเครื่องคุณด้วยนะครับ
	connStr := "host=localhost port=5432 user=postgres password=yourpassword dbname=dorm_booking sslmode=disable TimeZone=Asia/Bangkok"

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

func dbCreateUser(u *User) error {
	return db.QueryRow(
		`INSERT INTO users (full_name, username, email, phone, password)
         VALUES ($1, $2, $3, $4, $5)
         RETURNING id`,
		u.FullName, u.Username, u.Email, u.Phone, u.Password,
	).Scan(&u.ID)
}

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

// ------------------ BOOKINGS DB FUNCTIONS (ส่วนที่เพิ่มใหม่) ------------------

// ฟังก์ชันนี้จะบันทึกลง Table bookings จริงๆ (รวม guest2 ด้วย)
func dbCreateBooking(b *Booking) error {
    // เพิ่ม guest1_name, guest1_phone, guest1_email เข้าไปในคำสั่ง SQL
    return db.QueryRow(
        `INSERT INTO bookings 
        (user_id, building, people, move_in_date, status, created_at, 
         guest1_name, guest1_phone, guest1_email, 
         guest2_name, guest2_phone, guest2_email)
         VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
         RETURNING id`,
        b.UserID, b.Building, b.People, b.MoveInDate, b.Status, b.CreatedAt,
        b.Guest1Name, b.Guest1Phone, b.Guest1Email, // <--- เพิ่มบรรทัดนี้
        b.Guest2Name, b.Guest2Phone, b.Guest2Email,
    ).Scan(&b.ID)
}

func dbListBookingsByUserID(userID int) ([]Booking, error) {
    rows, err := db.Query(
        `SELECT id, user_id, building, people, move_in_date, status, created_at,
                guest1_name, guest1_phone, guest1_email,
                guest2_name, guest2_phone, guest2_email
         FROM bookings
         WHERE user_id = $1
         ORDER BY created_at DESC`,
        userID,
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var list []Booking
    for rows.Next() {
        var b Booking
        // Scan ให้ครบทุกตัว
        if err := rows.Scan(&b.ID, &b.UserID, &b.Building, &b.People, &b.MoveInDate, &b.Status, &b.CreatedAt,
            &b.Guest1Name, &b.Guest1Phone, &b.Guest1Email, // <--- เพิ่มตรงนี้
            &b.Guest2Name, &b.Guest2Phone, &b.Guest2Email); err != nil {
            return nil, err
        }
        list = append(list, b)
    }
    return list, nil
}

func dbHasActiveBooking(userID int) (bool, error) {
	var exists bool
	// SELECT EXISTS จะคืนค่า true ถ้าเจอข้อมูล, false ถ้าไม่เจอ
	query := `SELECT EXISTS(SELECT 1 FROM bookings 
              WHERE user_id = $1 AND status IN ('pending', 'approved'))`
	
	err := db.QueryRow(query, userID).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}

// เช็คว่าชื่อคนๆ นี้ มีการจองค้างอยู่ไหม (ไม่ว่าเป็น guest1 หรือ guest2)
func dbIsNameAlreadyBooked(name string) (bool, error) {
    // ถ้าชื่อว่างเปล่า ไม่ต้องเช็ค (ผ่านเลย)
    if name == "" {
        return false, nil
    }

    var exists bool
    // เช็คทั้งช่อง guest1_name และ guest2_name
    query := `SELECT EXISTS(
        SELECT 1 FROM bookings 
        WHERE (guest1_name = $1 OR guest2_name = $1)
        AND status IN ('pending', 'approved')
    )`
    
    err := db.QueryRow(query, name).Scan(&exists)
    if err != nil {
        return false, err
    }
    return exists, nil
}