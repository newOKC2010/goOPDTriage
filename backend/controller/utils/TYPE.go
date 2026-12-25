package utils

import (
	"time"

	loadenv "opd/loadenv"
)

// OPDAlert ผู้ป่วยนัดที่เปิดบัตรแล้ว รอคัดกรองเกิน threshold
type OPDAlert struct {
	VN           string `json:"vn"`
	HN           string `json:"hn"`
	FullName     string `json:"full_name"`
	RegTime      string `json:"reg_time"`  // เวลาเปิดบัตร
	ApptTime     string `json:"appt_time"` // เวลานัดไว้ (oapp.nexttime)
	ElapsedMin   int    `json:"elapsed_min"`
	ThresholdMin int    `json:"threshold_min"`
	Round        int    `json:"round"` // เกิน threshold มาแล้วกี่รอบ (40m: รอ 160 นาที = รอบ 4)
	IsNCD        bool   `json:"is_ncd"`
	ClinicName   string `json:"clinic_name"`
	Message      string `json:"message"`
	Alert        bool   `json:"alert"` // true = ถึงรอบแจ้งเตือน (กระพริบ + เสียง)
	Alerted      bool   `json:"-"`     // เคยแจ้งเตือนแล้ว
}

// OPDWaitHistory แถว log จาก opd_wait_monitor สำหรับดูย้อนหลัง/ทำ report
type OPDWaitHistory struct {
	VN           string  `json:"vn"`
	HN           string  `json:"hn"`
	IsNCD        *bool   `json:"is_ncd"`
	Clinic       *string `json:"clinic"`
	RegAt        string  `json:"reg_at"`
	ApptTime     *string `json:"appt_time"`
	FirstAlertAt *string `json:"first_alert_at"`
	ScreenedAt   *string `json:"screened_at"`
	WaitMin      *int    `json:"wait_min"`
	AlertCount   int     `json:"alert_count"`
	Status       string  `json:"status"` // T=กำลังเฝ้า F=ปิดแล้ว
}

// PendingWait ผล query ดิบจากฐาน (ใช้ภายใน service)
type PendingWait struct {
	Alert        OPDAlert
	RegAt        time.Time
	ApptAt       *time.Time
	Clinic       *string // รหัส clinic ของใบนัด (oapp.clinic)
	ElapsedSec   int // วินาทีที่รอตั้งแต่เปิดบัตร
	LastAlertSec int // วินาทีที่รอ ณ ตอนแจ้งล่าสุด (0 = ยังไม่เคยแจ้ง)
}

// WaitThreshold โหลดจาก .env ตอน startup (เช่น 40m)
var WaitThreshold = loadenv.LoadWaitThreshold()

// NCDClinics รหัส clinic ที่นับเป็น NCD โหลดจาก .env ตอน startup
var NCDClinics = loadenv.LoadNCDClinics()
