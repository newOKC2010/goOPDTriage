package opd

import (
	"fmt"
	"log"
	"regexp"
	"strings"
	"time"

	"opd/controller/utils"
	conn "opd/database"
)

// EnsureMonitorTable สร้างตารางเก็บ log เวลารอ (ไม่ใช้ trigger — backend เขียนเองตอนเจอเคส)
func EnsureMonitorTable() {
	_, err := conn.Db.Exec(`
		CREATE TABLE IF NOT EXISTS opd_wait_monitor (
			id             SERIAL PRIMARY KEY,
			vn             VARCHAR(20) NOT NULL UNIQUE,
			hn             VARCHAR(20) NOT NULL,
			is_ncd         BOOLEAN,
			clinic         VARCHAR(5),
			reg_at         TIMESTAMP NOT NULL,
			appt_time      TIME,
			first_alert_at TIMESTAMP,
			last_alert_at  TIMESTAMP,
			alert_count    INTEGER DEFAULT 0,
			screened_at    TIMESTAMP,
			wait_min       INTEGER,
			status         CHAR(1) DEFAULT 'T',
			created_at     TIMESTAMP DEFAULT NOW()
		)
	`)
	if err != nil {
		log.Fatalf("[OPD] สร้างตาราง opd_wait_monitor ไม่สำเร็จ: %v", err)
	}
	migrateMonitorTable()
	log.Println("[OPD] table opd_wait_monitor ✓")
}

// migrateMonitorTable เพิ่ม column ให้ตารางเดิม + เติม clinic/is_ncd ย้อนจาก oapp + ลบ full_name
func migrateMonitorTable() {
	stmts := []string{
		`ALTER TABLE opd_wait_monitor ADD COLUMN IF NOT EXISTS is_ncd BOOLEAN`,
		`ALTER TABLE opd_wait_monitor ADD COLUMN IF NOT EXISTS clinic VARCHAR(5)`,
		// เติม clinic ให้ row เก่าจากใบนัด (visit_vn หรือ hn+nextdate)
		`UPDATE opd_wait_monitor m SET clinic = a.clinic
		 FROM oapp a
		 WHERE m.clinic IS NULL
		   AND (a.visit_vn = m.vn OR (a.hn = m.hn AND a.nextdate = m.reg_at::date))`,
		`ALTER TABLE opd_wait_monitor DROP COLUMN IF EXISTS full_name`,
	}
	for _, q := range stmts {
		if _, err := conn.Db.Exec(q); err != nil {
			log.Fatalf("[OPD] ALTER opd_wait_monitor ไม่สำเร็จ: %v", err)
		}
	}
	// เติม is_ncd ตามรหัส clinic ใน env (รหัสเป็นตัวเลข/ตัวอักษรเท่านั้น)
	codes := []string{}
	ok := regexp.MustCompile(`^[A-Za-z0-9]+$`)
	for c := range utils.NCDClinics {
		if ok.MatchString(c) {
			codes = append(codes, fmt.Sprintf("'%s'", c))
		}
	}
	if len(codes) > 0 {
		if _, err := conn.Db.Exec(fmt.Sprintf(
			`UPDATE opd_wait_monitor SET is_ncd = clinic IN (%s) WHERE is_ncd IS NULL AND clinic IS NOT NULL`,
			strings.Join(codes, ","))); err != nil {
			log.Fatalf("[OPD] backfill is_ncd ไม่สำเร็จ: %v", err)
		}
	}
}

// RecordAlert upsert vn ที่ถึงรอบแจ้ง (นับ alert_count ไว้ดูว่าโดนเตือนกี่รอบ)
func RecordAlert(vn, hn string, clinic *string, isNCD bool, regAt time.Time, apptTime *time.Time) {
	_, err := conn.Db.Exec(`
		INSERT INTO opd_wait_monitor (vn, hn, clinic, is_ncd, reg_at, appt_time, first_alert_at, last_alert_at, alert_count)
		VALUES ($1, $2, $3, $4, $5, $6, NOW(), NOW(), 1)
		ON CONFLICT (vn) DO UPDATE SET
			last_alert_at = NOW(),
			alert_count   = opd_wait_monitor.alert_count + 1,
			status        = 'T'
	`, vn, hn, clinic, isNCD, regAt, apptTime)
	if err != nil {
		log.Printf("[OPD] RecordAlert vn=%s error: %v", vn, err)
	}
}

// ClearResolved ปิด monitor 'T' ที่คัดกรองแล้ว, ย้ายเข้า ER, หรือเลยวันไปแล้ว
// wait_min บันทึกเฉพาะเคสที่มีเวลาคัดกรองจริง (เก็บไว้ทำ report)
func ClearResolved() {
	_, err := conn.Db.Exec(`
		UPDATE opd_wait_monitor m
		SET status      = 'F',
			screened_at = scr.t,
			wait_min    = CASE WHEN scr.t IS NOT NULL
				THEN FLOOR(EXTRACT(EPOCH FROM (scr.t - m.reg_at)) / 60)::INT END
		FROM (
			SELECT m2.vn,
				COALESCE(
					(SELECT MIN(b.screen_date + b.screen_time) FROM opdscreen_bp b WHERE b.vn = m2.vn),
					(SELECT MIN(s.service_begin_datetime) FROM ovst_service_time s
					 WHERE s.vn = m2.vn AND s.ovst_service_time_type_code = 'OPD-SCREEN'
					   AND s.service_begin_datetime IS NOT NULL)
				) AS t
			FROM opd_wait_monitor m2
			WHERE m2.status = 'T'
		) scr
		WHERE m.vn = scr.vn
			AND m.status = 'T'
			AND (
				scr.t IS NOT NULL
				OR EXISTS (SELECT 1 FROM er_regist e WHERE e.vn = m.vn)
				OR EXISTS (SELECT 1 FROM ovstdiag d WHERE d.vn = m.vn)
				OR EXISTS (
					SELECT 1 FROM ovst_service_time s2
					WHERE s2.vn = m.vn AND s2.ovst_service_time_type_code = 'OPD-DOCTOR'
					  AND s2.service_begin_datetime IS NOT NULL
				)
				OR m.reg_at::date < CURRENT_DATE
			)
	`)
	if err != nil {
		log.Printf("[OPD] ClearResolved error: %v", err)
	}
}
