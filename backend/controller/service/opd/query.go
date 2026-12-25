package opd

import (
	"strings"

	"opd/controller/utils"
	conn "opd/database"
)

// GetPendingOPDWait ดึง visit วันนี้ที่ "มาตามนัด" (oapp) แต่ยังไม่ถูกคัดกรอง
// marker คัดกรอง: opdscreen_bp หรือ ovst_service_time 'OPD-SCREEN'
// ตัดเคส ER (er_regist) ออก และ hn เดียวหลาย visit เอา vn แรกสุดของวัน
func GetPendingOPDWait() ([]utils.PendingWait, error) {
	db := conn.Db
	query := `
		SELECT
			o.vn,
			o.hn,
			CONCAT(pt.pname, pt.fname, ' ', pt.lname) AS full_name,
			(o.vstdate + o.vsttime) AS reg_at,
			ap.nexttime,
			FLOOR(EXTRACT(EPOCH FROM (NOW() - (o.vstdate + o.vsttime))))::INT AS elapsed_sec,
			COALESCE(FLOOR(EXTRACT(EPOCH FROM (m.last_alert_at - (o.vstdate + o.vsttime))))::INT, 0) AS last_alert_sec,
			(m.last_alert_at IS NOT NULL) AS alerted,
			COALESCE(ap.clinics, '') AS clinics,
			COALESCE(ap.clinic_names, '') AS clinic_name
		FROM ovst o
		JOIN patient pt ON pt.hn = o.hn
		-- รวมใบนัดวันนี้ทุกใบของคนไข้ (นัด 2 คลินิกในวันเดียวต้องเห็นทั้งคู่)
		JOIN LATERAL (
			SELECT MIN(a.nexttime) AS nexttime,
				STRING_AGG(DISTINCT a.clinic::TEXT, ',') AS clinics,
				STRING_AGG(DISTINCT c.name::TEXT, ', ') AS clinic_names
			FROM oapp a
			LEFT JOIN clinic c ON c.clinic = a.clinic
			WHERE a.visit_vn = o.vn
			   OR (a.hn = o.hn AND a.nextdate = o.vstdate)
			HAVING COUNT(*) > 0
		) ap ON true
		LEFT JOIN opd_wait_monitor m ON m.vn = o.vn AND m.status = 'T'
		WHERE o.vstdate = CURRENT_DATE
			AND o.vn = (SELECT MIN(o2.vn) FROM ovst o2 WHERE o2.hn = o.hn AND o2.vstdate = o.vstdate)
			AND NOT EXISTS (SELECT 1 FROM er_regist e WHERE e.vn = o.vn)
			AND NOT EXISTS (SELECT 1 FROM opdscreen_bp b WHERE b.vn = o.vn)
			AND NOT EXISTS (
				SELECT 1 FROM ovst_service_time s
				WHERE s.vn = o.vn
				  AND s.ovst_service_time_type_code = 'OPD-SCREEN'
				  AND s.service_begin_datetime IS NOT NULL
			)
			-- visit เดินหน้าไปแล้ว (พบหมอ/ลง dx) = ไม่ใช่เคสรอคัดกรองอีกต่อไป
			AND NOT EXISTS (SELECT 1 FROM ovstdiag d WHERE d.vn = o.vn)
			AND NOT EXISTS (
				SELECT 1 FROM ovst_service_time s2
				WHERE s2.vn = o.vn
				  AND s2.ovst_service_time_type_code = 'OPD-DOCTOR'
				  AND s2.service_begin_datetime IS NOT NULL
			)
		ORDER BY o.vsttime
	`
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []utils.PendingWait
	for rows.Next() {
		var p utils.PendingWait
		if err := rows.Scan(
			&p.Alert.VN, &p.Alert.HN, &p.Alert.FullName,
			&p.RegAt, &p.ApptAt, &p.ElapsedSec,
			&p.LastAlertSec, &p.Alert.Alerted,
			&p.Clinics, &p.Alert.ClinicName,
		); err != nil {
			return nil, err
		}
		for _, c := range strings.Split(p.Clinics, ",") {
			p.Alert.IsNCD = p.Alert.IsNCD || utils.NCDClinics[c]
			p.Alert.IsGeneral = p.Alert.IsGeneral || utils.GeneralClinics[c]
		}
		p.Alert.ElapsedMin = p.ElapsedSec / 60
		p.Alert.RegTime = p.RegAt.Format("15:04:05")
		if p.ApptAt != nil {
			p.Alert.ApptTime = p.ApptAt.Format("15:04")
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

// GetWaitHistory ดึง log เวลารอจาก opd_wait_monitor ย้อนหลัง N วัน
func GetWaitHistory(days int) ([]utils.OPDWaitHistory, error) {
	db := conn.Db
	rows, err := db.Query(`
		SELECT vn, hn, is_ncd, is_general, clinic, reg_at::TEXT, appt_time::TEXT,
			first_alert_at::TEXT, screened_at::TEXT,
			wait_min, alert_count, status
		FROM opd_wait_monitor
		WHERE reg_at >= CURRENT_DATE - ($1 * INTERVAL '1 day')
		ORDER BY reg_at DESC
	`, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []utils.OPDWaitHistory
	for rows.Next() {
		var h utils.OPDWaitHistory
		if err := rows.Scan(
			&h.VN, &h.HN, &h.IsNCD, &h.IsGeneral, &h.Clinic, &h.RegAt, &h.ApptTime,
			&h.FirstAlertAt, &h.ScreenedAt,
			&h.WaitMin, &h.AlertCount, &h.Status,
		); err != nil {
			return nil, err
		}
		list = append(list, h)
	}
	return list, rows.Err()
}
