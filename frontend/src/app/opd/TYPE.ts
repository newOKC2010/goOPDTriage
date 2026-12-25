export interface OPDAlert {
  vn: string
  hn: string
  full_name: string
  reg_time: string    // เวลาเปิดบัตร
  appt_time: string   // เวลานัดไว้
  elapsed_min: number
  threshold_min: number
  round: number       // เกิน threshold มาแล้วกี่รอบ
  is_ncd: boolean     // นัดคลินิก NCD (เบาหวาน/ความดัน/ไต/warfarin)
  clinic_name: string
  message: string
  alert: boolean // true = ถึงรอบแจ้งเตือน (กระพริบ + เสียง)
}

// filter หน้าจอ: ทั้งหมด / เฉพาะ NCD / เฉพาะ OPD ทั่วไป (มีผลกับ card และเสียง)
export type OPDFilter = 'all' | 'ncd' | 'general'

// card ที่แสดงบนจอ: blinking = กำลังกระพริบ + เสียง
export type OPDAlertCardData = OPDAlert & { blinking: boolean }

// สีตามรอบ: 1 เหลือง, 2 ส้ม, 3 ขึ้นไป แดง
export const ROUND_COLOR = {
  1: { bg: 'bg-yellow-50', border: 'border-yellow-400', badge: 'bg-yellow-500', text: 'text-yellow-600', ring: 'ring-yellow-400' },
  2: { bg: 'bg-orange-50', border: 'border-orange-500', badge: 'bg-orange-500', text: 'text-orange-600', ring: 'ring-orange-500' },
  3: { bg: 'bg-red-50',    border: 'border-red-500',    badge: 'bg-red-500',    text: 'text-red-600',    ring: 'ring-red-500' },
} as const

export function roundColor(round: number) {
  return ROUND_COLOR[round >= 3 ? 3 : round === 2 ? 2 : 1]
}
