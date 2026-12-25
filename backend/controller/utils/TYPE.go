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
	IsNCD        bool   `json:"is_ncd"`     // มีใบนัดคลินิก NCD วันนี้
	IsGeneral    bool   `json:"is_general"` // มีใบนัดคลินิก OPD ทั่วไปวันนี้ (นัด 2 คลินิกเป็นได้ทั้งคู่)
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
	IsGeneral    *bool   `json:"is_general"`
	Clinic       *string `json:"clinic"` // รหัส clinic ที่นัด คั่นด้วย , ถ้านัดหลายคลินิก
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
	Clinics      string // รหัส clinic ของใบนัดวันนี้ทุกใบ คั่นด้วย ,
	ElapsedSec   int // วินาทีที่รอตั้งแต่เปิดบัตร
	LastAlertSec int // วินาทีที่รอ ณ ตอนแจ้งล่าสุด (0 = ยังไม่เคยแจ้ง)
}

// Snapshot ข้อมูลที่ส่งให้จอทุกรอบ: DBOk=false คือรอบล่าสุดอ่านฐานไม่ได้ Alerts เป็นของรอบที่สำเร็จล่าสุด
type Snapshot struct {
	DBOk      bool       `json:"db_ok"`
	CheckedAt string     `json:"checked_at"` // เวลาที่อ่านฐานสำเร็จล่าสุด (HH:MM)
	Alerts    []OPDAlert `json:"alerts"`
}

// WaitThreshold โหลดจาก .env ตอน startup (เช่น 40m)
var WaitThreshold = loadenv.LoadWaitThreshold()

// NCDClinics รหัส clinic ที่นับเป็น NCD โหลดจาก .env ตอน startup
var NCDClinics = loadenv.LoadNCDClinics()

// GeneralClinics รหัส clinic ที่นับเป็น OPD ทั่วไป โหลดจาก .env ตอน startup
var GeneralClinics = loadenv.LoadGeneralClinics()
