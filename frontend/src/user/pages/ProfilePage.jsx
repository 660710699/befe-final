import React, { useEffect, useState } from "react";
import "../styles/ProfilePage.css";

function ProfilePage() {
    // 1. State สำหรับข้อมูล User (ส่วนบน)
    const [user, setUser] = useState({
        fullName: "กำลังโหลด...",
        phone: "-",
        email: "-"
    });

    // 2. State สำหรับข้อมูลการจอง (ส่วนล่างที่ต้องการแก้)
    const [bookings, setBookings] = useState([]); 

    useEffect(() => {
        // ฟังก์ชันดึงข้อมูล User
        const fetchProfile = async () => {
            try {
                const res = await fetch("http://localhost:8080/api/profile", {
                    method: "GET",
                    credentials: "include",
                });
                if (res.ok) {
                    const data = await res.json();
                    setUser(data);
                }
            } catch (err) {
                console.error("Error fetching profile:", err);
            }
        };

        // ฟังก์ชันดึงข้อมูล Bookings (เพิ่มใหม่)
        const fetchBookings = async () => {
            try {
                const res = await fetch("http://localhost:8080/api/bookings", {
                    method: "GET",
                    credentials: "include", // สำคัญ! เพื่อให้รู้ว่าเป็น booking ของใคร
                });
                if (res.ok) {
                    const data = await res.json();
                    setBookings(data); // เก็บข้อมูลลง State
                }
            } catch (err) {
                console.error("Error fetching bookings:", err);
            }
        };

        fetchProfile();
        fetchBookings(); // เรียกใช้ฟังก์ชัน
    }, []);

    const formatDateThai = (iso) => {
        if (!iso) return { dateText: "xx/xx/xxxx", fullText: "" };
        const d = new Date(iso);
        const day = d.getDate().toString().padStart(2, "0");
        const month = (d.getMonth() + 1).toString().padStart(2, "0");
        const year = d.getFullYear() + 543;
        const hh = d.getHours().toString().padStart(2, "0");
        const mm = d.getMinutes().toString().padStart(2, "0");

        return {
            dateText: `${day}/${month}/${year}`,
            fullText: `จองเมื่อ: ${day}/${month}/${year}`, // ปรับ format ให้สวยงาม
        };
    };

    // Logic หาการจองล่าสุด (ตัวแรกสุด หรือ bookings[0] เพราะ Backend เรียง DESC มาให้แล้ว)
    const latestBooking = bookings.length > 0 ? bookings[0] : null;

    const moveInFormatted = latestBooking
        ? formatDateThai(latestBooking.moveInDate).dateText
        : "xx/xx/xxxx";

    const bookingCreatedText = latestBooking
        ? formatDateThai(latestBooking.createdAt).fullText
        : "";

    // แปลงสถานะจากอังกฤษเป็นไทย
    const getStatusText = (status) => {
        if (status === 'pending') return 'รอตรวจสอบ / รอทำสัญญา';
        if (status === 'approved') return 'อนุมัติแล้ว';
        if (status === 'rejected') return 'ไม่ผ่านการอนุมัติ';
        return status;
    };

    return (
        <main className="profile-wrapper">
            <div className="profile-container">
                {/* ส่วนข้อมูลผู้ใช้ (คงเดิม) */}
                <section className="profile-card">
                    <h2 className="profile-name">{user.fullName}</h2>
                    <p className="profile-phone">{user.phone}</p>
                    <p className="profile-email">{user.email}</p>
                </section>

                {/* --- ส่วนประวัติการจอง (แก้ไขให้ใช้ข้อมูลจาก DB) --- */}
                <section className="history-section">
                    <h2 className="history-title">ประวัติการจอง</h2>

                    {latestBooking ? (
                        <div className="history-card">
                            <div className="history-header">
                                <p>{bookingCreatedText}</p>
                                <a href="#" className="history-link">ขั้นตอนการทำสัญญา</a>
                            </div>

                            <table className="history-table">
                                <thead>
                                    <tr>
                                        <th>อาคาร</th>
                                        <th>จำนวนผู้เข้า</th>
                                        <th>วันที่เข้าพัก</th>
                                    </tr>
                                </thead>
                                <tbody>
                                    <tr>
                                        {/* ใช้ field ที่ตรงกับ JSON จาก Go Backend */}
                                        <td>{latestBooking.building}</td> 
                                        <td>{latestBooking.people} คน</td>
                                        <td>{moveInFormatted}</td>
                                    </tr>
                                </tbody>
                            </table>

                            <div className="history-status">
                                <p>
                                    <strong>สถานะ: </strong> 
                                    <span className="status-orange">
                                        {getStatusText(latestBooking.status)}
                                    </span>
                                </p>
                                <p><strong>วันที่สัญญา:</strong> รอแจ้ง (ภายใน 24 ชม.)</p>
                                <p><strong>เลขห้อง:</strong> แจ้งในวันทำสัญญา</p>
                            </div>
                        </div>
                    ) : (
                        // กรณีไม่มีข้อมูลจอง
                        <div className="history-card" style={{textAlign:"center", padding:"20px", color:"#888"}}>
                            <p>ยังไม่มีประวัติการจองห้องพัก</p>
                        </div>
                    )}
                </section>
                {/* -------------------------------------------------- */}
            </div>
        </main>
    );
}

export default ProfilePage;