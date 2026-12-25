export interface OPDAlert {
  vn: string
  hn: string
  full_name: string
  reg_time: string    // เวลาเปิดบัตร
  appt_time: string   // เวลานัดไว้
  elapsed_min: number
  threshold_min: number
  message: string
  alert: boolean // true = ถึงรอบแจ้งเตือน (กระพริบ + เสียง)
}

// card ที่แสดงบนจอ: blinking = กำลังกระพริบ + เสียง
export type OPDAlertCardData = OPDAlert & { blinking: boolean }
