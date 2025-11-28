import React, { useEffect, useState } from "react";
import "../styles/ProfilePage.css";

// ลบ const dummyUser ออกไปแล้ว

function ProfilePage() {
    const [bookingHistory, setBookingHistory] = useState([]);
    
    // 1. เพิ่ม State สำหรับเก็บข้อมูล User จาก Database
    const [user, setUser] = useState({
        fullName: "กำลังโหลด...",
        phone: "-",
        email: "-"
    });

    useEffect(() => {
        // --- ส่วนที่เพิ่มใหม่: ดึงข้อมูล User จาก Backend ---
        const fetchProfile = async () => {
            try {
                const res = await fetch("http://localhost:8080/api/profile", {
                    method: "GET",
                    credentials: "include", // ส่ง Cookie session ไปยืนยันตัวตน
                });
                
                if (res.ok) {
                    const data = await res.json();
                    setUser(data); // อัปเดตข้อมูลจริงลงหน้าเว็บ
                } else {
                    setUser({ fullName: "กรุณาเข้าสู่ระบบ", phone: "", email: "" });
                }
            } catch (err) {
                console.error("Error fetching profile:", err);
            }
        };
        fetchProfile();
        // ------------------------------------------------

        // --- ส่วนเดิม: ดึงประวัติการจองจาก LocalStorage (คงไว้ตามเดิม) ---
        try {
            const data = JSON.parse(localStorage.getItem("bookingHistory") || "[]");
            setBookingHistory(data);
        } catch (err) {
            console.error("Failed to load booking history", err);
        }
    }, []);

    const formatDateThai = (iso) => {
        if (!iso) return { dateText: "xx/xx/xxxx", fullText: "" }; // แก้ไข return ให้ตรง format object
        const d = new Date(iso);
        const day = d.getDate().toString().padStart(2, "0");
        const month = (d.getMonth() + 1).toString().padStart(2, "0");
        const year = d.getFullYear() + 543;
        const hh = d.getHours().toString().padStart(2, "0");
        const mm = d.getMinutes().toString().padStart(2, "0");

        return {
            dateText: `${day}/${month}/${year}`,
            fullText: `จองเมื่อ: ${day}/${month}/${year} เวลา ${hh}:${mm} น.`,
        };
    };

    const hasBooking = bookingHistory.length > 0;
    const latestBooking =
        hasBooking && bookingHistory[bookingHistory.length - 1];

    const moveInFormatted = latestBooking
        ? formatDateThai(latestBooking.moveInDate).dateText
        : "xx/xx/xxxx";

    // ส่วนนี้ไม่ได้ใช้ใน UI เดิมแต่คงไว้ตามโค้ดต้นฉบับ
    const bookingCreatedText = latestBooking
        ? formatDateThai(latestBooking.createdAt).fullText
        : "";

    return (
        <main className="profile-wrapper">
            <div className="profile-container">
                
                {/* --- ส่วนที่แก้ไข: การ์ดข้อมูลผู้ใช้ (ใช้ state 'user' แทน dummyUser) --- */}
                <section className="profile-card">
                    <h2 className="profile-name">{user.fullName}</h2>
                    <p className="profile-phone">{user.phone}</p>
                    <p className="profile-email">{user.email}</p>
                </section>
                {/* --------------------------------------------------------------- */}

                {/* ประวัติการจอง (คงเดิมทุกอย่าง) */}
                <section className="history-section">
                    <h2 className="history-title">ประวัติการจอง</h2>

                    <div className="history-card">

                        <div className="history-header">
                            {/* ตรงนี้เป็น Hardcode เดิมของคุณ ถ้าอยากให้แก้บอกได้ครับ */}
                            <p>จองเมื่อ: 22/11/2568</p>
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
                                    {/* เช็คก่อนว่ามี latestBooking ไหมเพื่อกัน error */}
                                    <td>{latestBooking ? latestBooking.building : "-"}</td>
                                    <td>{latestBooking ? latestBooking.numPeople : "-"}</td>
                                    <td>{moveInFormatted}</td>
                                </tr>
                            </tbody>
                        </table>

                        <div className="history-status">
                            <p><strong>สถานะ:</strong> <span className="status-orange">รอทำสัญญา</span></p>
                            <p><strong>วันที่สัญญา:</strong> รอแจ้ง (ภายใน 24 ชม.)</p>
                            <p><strong>เลขห้อง:</strong> แจ้งในวันทำสัญญา</p>
                        </div>

                    </div>
                </section>
            </div>
        </main>
    );
}

export default ProfilePage;