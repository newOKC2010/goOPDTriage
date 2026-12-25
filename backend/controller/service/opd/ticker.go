package opd

import (
	"log"
	"time"

	"opd/controller/utils"
)

// isAlertDue ถึงรอบแจ้งเมื่อ elapsed ข้ามพหุคูณใหม่ของ threshold (40m → 40, 80, 120...)
// คิดเป็นวินาทีเพื่อรองรับ threshold หน่วย s (ถ้าคิดเป็นนาที 40s จะเป็น 0 แล้วหารศูนย์)
func isAlertDue(elapsedSec, lastAlertSec, thresholdSec int) bool {
	if thresholdSec <= 0 {
		return false
	}
	return elapsedSec >= thresholdSec && elapsedSec/thresholdSec > lastAlertSec/thresholdSec
}

func checkAndBroadcast() {
	thresholdSec := int(utils.WaitThreshold.Seconds())
	thresholdMin := thresholdSec / 60

	ClearResolved()

	list, err := GetPendingOPDWait()
	if err != nil {
		log.Printf("[OPD] query error: %v", err)
		Hub.broadcastDBError()
		return
	}

	// ส่ง card ที่เกิน threshold ทั้งหมดทุกรอบ (vn ที่ไม่อยู่ในรายการ = frontend ลบ card)
	alerts := []utils.OPDAlert{}
	for _, p := range list {
		a := p.Alert
		a.ThresholdMin = thresholdMin
		a.Alert = isAlertDue(p.ElapsedSec, p.LastAlertSec, thresholdSec)
		if thresholdSec > 0 {
			a.Round = p.ElapsedSec / thresholdSec
		}
		if a.Alert {
			log.Printf("[OPD] HN:%-8s นัด %s เปิดบัตร %s รอคัดกรอง %3d/%d นาที",
				a.HN, a.ApptTime, a.RegTime, a.ElapsedMin, thresholdMin)
			RecordAlert(p.Alert.VN, p.Alert.HN, p.Clinics, p.Alert.IsNCD, p.Alert.IsGeneral, p.RegAt, p.ApptAt)
		}
		if a.Alert || a.Alerted {
			a.Message = a.FullName
			alerts = append(alerts, a)
		}
	}
	Hub.broadcast(alerts)
}

// StartOPDTicker เช็คทุก 1 นาที — ไม่ใช้ trigger ไม่ใช้ pg_notify
func StartOPDTicker() {
	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()

		log.Println("[OPD] เริ่มเฝ้าคนไข้นัดรอคัดกรอง (ทุก 1 นาที)...")
		checkAndBroadcast()

		for range ticker.C {
			checkAndBroadcast()
		}
	}()
}
