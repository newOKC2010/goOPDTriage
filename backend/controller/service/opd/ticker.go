package opd

import (
	"log"
	"time"

	"opd/controller/utils"
)

func checkAndBroadcast() {
	thresholdMin := int(utils.WaitThreshold.Minutes())

	ClearResolved()

	list, err := GetPendingOPDWait()
	if err != nil {
		log.Printf("[OPD] query error: %v", err)
		return
	}

	// ส่ง card ที่เกิน threshold ทั้งหมดทุกรอบ (vn ที่ไม่อยู่ในรายการ = frontend ลบ card)
	alerts := []utils.OPDAlert{}
	for _, p := range list {
		a := p.Alert
		a.ThresholdMin = thresholdMin
		// แจ้งรอบใหม่ทุกครั้งที่ elapsed ข้ามพหุคูณของ threshold (40m → แจ้งที่ 40, 80, 120...)
		a.Alert = a.ElapsedMin >= thresholdMin && a.ElapsedMin/thresholdMin > a.LastAlertMin/thresholdMin
		if a.Alert {
			log.Printf("[OPD] HN:%-8s นัด %s เปิดบัตร %s รอคัดกรอง %3d/%d นาที  %s",
				a.HN, a.ApptTime, a.RegTime, a.ElapsedMin, thresholdMin, a.FullName)
			RecordAlert(p.Alert.VN, p.Alert.HN, p.RegAt, p.ApptAt)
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
