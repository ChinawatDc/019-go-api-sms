# 📱 019-go-api-sms
## Go API – ส่ง SMS ผ่าน Twilio หรือ Firebase (FCM)

โปรเจกต์นี้เป็นส่วนหนึ่งของ **Go API Backend Course**  
มุ่งเน้นการสร้าง API สำหรับส่ง **SMS จริงด้วย Twilio**  
และอธิบายทางเลือกฝั่ง **Firebase (FCM / OTP)** สำหรับระบบแจ้งเตือน

---

## ✅ คุณสมบัติ
- ส่ง SMS จริงผ่าน **Twilio**
- รองรับสลับ Provider (Twilio / Firebase)
- โครงสร้าง Production-ready
- API เรียบง่าย ใช้งานได้ทันที
- เหมาะสำหรับ Notification / OTP / Alert System

---

## 📁 โครงสร้างโปรเจกต์

```
019-go-api-sms
├─ go.mod
├─ .env.example
├─ cmd/api/main.go
├─ internal
│  ├─ config
│  │  └─ config.go
│  ├─ sms
│  │  ├─ sms.go
│  │  ├─ twilio_client.go
│  │  └─ fcm_client.go
│  └─ httpserver
│     ├─ router.go
│     └─ handlers.go
└─ README.md
```

---

## 🧰 Tech Stack
- Go 1.22+
- Gin Web Framework
- Twilio REST API (SMS)
- Firebase (FCM / OTP – ทางเลือก)
- RESTful API

---

## 🚀 การติดตั้งและใช้งาน

### 1️⃣ ตั้งค่า Go Module
```bash
go mod edit -module=github.com/ChinawatDc/019-go-api-sms
go mod tidy
```

---

### 2️⃣ ตั้งค่า Environment
```bash
Copy-Item .env.example .env
```

ตัวอย่าง `.env` (Twilio)

```env
APP_PORT=8080
SMS_PROVIDER=twilio

TWILIO_ACCOUNT_SID=ACxxxxxxxxxxxxxxxxxxxx
TWILIO_AUTH_TOKEN=xxxxxxxxxxxxxxxxxxxx
TWILIO_FROM=+1xxxxxxxxxx
```

> 📌 `TWILIO_FROM` ต้องเป็นเบอร์ที่ Twilio อนุญาต

---

### 3️⃣ รันเซิร์ฟเวอร์
```bash
go run cmd/api/main.go
```

ผลลัพธ์:
```
server running :8080 (provider=twilio)
```

---

## 📮 API Endpoints

### 🔹 Health Check
```
GET /api/health
```

---

### 🔹 ส่ง SMS
```
POST /api/sms/send
```

Payload:
```json
{
  "to": "+669xxxxxxxx",
  "message": "Hello from Go API + Twilio 🚀"
}
```

Response:
```json
{
  "ok": true,
  "result": {
    "provider": "twilio",
    "id": "SMxxxxxxxxxxxxxxxx"
  }
}
```

---

## 🔥 Twilio Setup (สรุป)
1. สมัคร https://www.twilio.com/
2. Verify เบอร์โทร
3. สร้าง SMS-enabled phone number
4. คัดลอก
   - Account SID
   - Auth Token
5. ใส่ใน `.env`

---

## ⚠️ Firebase กับ SMS (ควรรู้)
- Firebase **ไม่มี API ส่ง SMS ทั่วไป**
- ใช้ได้หลัก ๆ ผ่าน:
  - Firebase Phone Auth (OTP)
  - Firebase Cloud Messaging (Push Notification)

> ในระบบจริง:  
> **SMS = Twilio / Push = FCM**

---

## 🎓 เหมาะสำหรับ
- ระบบแจ้งเตือน (Notification)
- OTP / Verify Phone
- Alert System
- Backend API Course

---

## 📌 Production Tips
- จำกัด rate การส่ง SMS
- Log message ID จาก Twilio
- ใช้ Queue ถ้ามีปริมาณสูง
- แยก SMS / Push Notification ชัดเจน

---

## 👨‍💻 Author
**Chinawat Daochai**  
Go Backend / Fullstack Developer  
Go API Course Series
# 018-go-api-notification-line
# 019-go-api-sms
# 019-go-api-sms
