import { OPDAlertCardData } from './TYPE'

export default function OPDAlertCard({ alert }: { alert: OPDAlertCardData }) {
  return (
    <div className={`rounded-xl border-l-4 px-4 py-3 shadow-md bg-amber-50 border-amber-500 ${alert.blinking ? 'er-blink ring-4 ring-amber-500' : ''}`}>
      <div className="flex items-center justify-between gap-3">
        {/* ซ้าย: ชื่อ + HN + นัด/เปิดบัตร */}
        <div className="flex flex-col gap-0.5">
          <span className="w-fit rounded-full px-3 py-0.5 text-xs font-bold text-white bg-amber-500">
            คนไข้นัด รอคัดกรอง
          </span>
          <p className="text-xl font-bold text-gray-900">{alert.full_name}</p>
          <p className="text-sm text-gray-500">
            HN: {alert.hn}
            {alert.appt_time && <> &nbsp;|&nbsp; นัด: {alert.appt_time} น.</>}
            &nbsp;|&nbsp; เปิดบัตร: {alert.reg_time} น.
          </p>
        </div>

        {/* ขวา: เวลารอ */}
        <div className="flex flex-col items-center gap-1.5 shrink-0">
          <span className="text-4xl font-black text-amber-600 leading-none">{alert.elapsed_min}</span>
          <span className="text-sm text-gray-500">นาที</span>
          <span className="text-xs text-gray-400">เกิน {alert.threshold_min} นาที</span>
        </div>
      </div>
    </div>
  )
}
