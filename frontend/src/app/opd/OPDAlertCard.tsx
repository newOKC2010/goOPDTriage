import { OPDAlertCardData, roundColor } from './TYPE'

export default function OPDAlertCard({ alert }: { alert: OPDAlertCardData }) {
  const color = roundColor(alert.round)

  return (
    <div className={`rounded-xl border-l-4 px-4 py-3 shadow-md ${color.bg} ${color.border} ${alert.blinking ? `er-blink ring-4 ${color.ring}` : ''}`}>
      <div className="flex items-center justify-between gap-3">
        {/* ซ้าย: รอบ + ชื่อ + HN + นัด/เปิดบัตร */}
        <div className="flex flex-col gap-0.5">
          <div className="flex gap-1.5">
            <span className={`w-fit rounded-full px-3 py-0.5 text-xs font-bold text-white ${color.badge}`}>
              รอบที่ {alert.round}
            </span>
            {alert.is_ncd && (
              <span className="w-fit rounded-full bg-purple-500 px-3 py-0.5 text-xs font-bold text-white">
                NCD
              </span>
            )}
            {alert.is_general && (
              <span className="w-fit rounded-full bg-sky-500 px-3 py-0.5 text-xs font-bold text-white">
                OPD ทั่วไป
              </span>
            )}
          </div>
          <p className="text-xl font-bold text-gray-900">{alert.full_name}</p>
          <p className="text-sm text-gray-500">
            HN: {alert.hn}
            {alert.appt_time && <> &nbsp;|&nbsp; นัด: {alert.appt_time} น.</>}
            &nbsp;|&nbsp; เปิดบัตร: {alert.reg_time} น.
            {alert.clinic_name && <> &nbsp;|&nbsp; {alert.clinic_name}</>}
          </p>
        </div>

        {/* ขวา: เวลารอ */}
        <div className="flex flex-col items-center gap-1.5 shrink-0">
          <span className={`text-4xl font-black leading-none ${color.text}`}>{alert.elapsed_min}</span>
          <span className="text-sm text-gray-500">นาที</span>
          <span className="text-xs text-gray-400">แจ้งทุก {alert.threshold_min} นาที</span>
        </div>
      </div>
    </div>
  )
}
