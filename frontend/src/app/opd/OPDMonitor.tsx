'use client'
import { useEffect, useRef } from 'react'
import { useOPDAlert } from './useOPDAlert'
import OPDAlertCard from './OPDAlertCard'
import { OPDFilter } from './TYPE'

const FILTERS: { key: OPDFilter; label: string }[] = [
  { key: 'all', label: 'ทั้งหมด' },
  { key: 'ncd', label: 'NCD' },
  { key: 'general', label: 'OPD ทั่วไป' },
]

export default function OPDMonitor() {
  const { alerts, recent, connected, dbOk, checkedAt, soundOn, soundBlocked, toggleSound, filter, setFilter } = useOPDAlert()
  // สถานะ: ต่อ backend ไม่ได้ (แดง) / backend อ่านฐานไม่ได้ ข้อมูลบนจอเป็นของเก่า (ส้ม) / ปกติ (น้ำเงิน)
  const ok = connected && dbOk
  const recentRef = useRef<HTMLDivElement>(null)
  const prevBlinking = useRef<Set<string>>(new Set())

  // เมื่อมี card ใหม่เริ่มกระพริบ → เลื่อนคอลัมน์ "เพิ่งครบรอบ" ขึ้นบนสุดให้เห็นทันที
  useEffect(() => {
    const nowBlinking = new Set(recent.filter((a) => a.blinking).map((a) => a.vn))
    const hasNew = [...nowBlinking].some((vn) => !prevBlinking.current.has(vn))
    if (hasNew) recentRef.current?.scrollTo({ top: 0 })
    prevBlinking.current = nowBlinking
  }, [recent])

  return (
    <div className="min-h-screen bg-gray-100 p-4">
      {/* Header */}
      <div className="mb-3 flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-amber-600">OPD Appointment Monitor</h1>
          <p className="text-sm text-gray-500">คนไข้นัดรอคัดกรองเกินกำหนด</p>
        </div>
        <div className="flex items-center gap-2">
          {/* filter NCD / OPD ทั่วไป */}
          <div className="flex overflow-hidden rounded-xl shadow-sm">
            {FILTERS.map((f) => (
              <button
                key={f.key}
                onClick={() => setFilter(f.key)}
                className={`px-4 py-2 text-sm font-bold transition-colors ${
                  filter === f.key
                    ? f.key === 'ncd' ? 'bg-purple-500 text-white' : 'bg-amber-500 text-white'
                    : 'bg-white text-gray-500 hover:bg-gray-50'
                }`}
              >
                {f.label}
              </button>
            ))}
          </div>

          {/* ปุ่มเสียง */}
          <button
            onClick={toggleSound}
            className={`flex flex-col items-center rounded-xl px-4 py-1.5 text-white transition-colors ${soundOn ? 'bg-green-500 hover:bg-green-600' : 'bg-gray-400 hover:bg-gray-500'}`}
          >
            <svg className="h-5 w-5" viewBox="0 0 24 24" fill="currentColor">
              {soundOn
                ? <><path d="M3 10v4h4l5 5V5L7 10H3z" /><path d="M16.5 12a4.5 4.5 0 00-2.5-4.03v8.05A4.5 4.5 0 0016.5 12z" /><path d="M14 3.23v2.06c2.89.86 5 3.54 5 6.71s-2.11 5.85-5 6.71v2.06c4.01-.91 7-4.49 7-8.77s-2.99-7.86-7-8.77z" /></>
                : <><path d="M3 10v4h4l5 5V5L7 10H3z" /><path d="M19.07 4.93l-1.41 1.41L20.24 9l-2.58 2.59 1.41 1.41L21.66 10.41 24.24 13l1.41-1.41L23.07 9l2.58-2.59-1.41-1.41L21.66 7.59 19.07 4.93z" transform="translate(-4 2) scale(0.9)" /></>
              }
            </svg>
            <span className="text-xs font-bold">เสียงแจ้งเตือน</span>
            <span className="text-xs">{soundOn ? '● เปิดอยู่' : '○ ปิดอยู่'}</span>
          </button>

          {/* สถานะการเชื่อมต่อ */}
          <div className={`flex flex-col items-center rounded-xl px-4 py-1.5 text-white ${ok ? 'bg-blue-500' : connected ? 'bg-orange-500' : 'bg-red-400'}`}>
            <svg className="h-5 w-5" viewBox="0 0 24 24" fill="currentColor">
              {ok
                ? <><path d="M12 21l3.5-4.67A5.98 5.98 0 0012 15c-1.3 0-2.5.41-3.5 1.33L12 21z" /><path d="M12 9c-2.97 0-5.66 1.08-7.76 2.86l1.8 2.4A8.95 8.95 0 0112 12c2.25 0 4.31.83 5.96 2.26l1.8-2.4A11.93 11.93 0 0012 9z" /><path d="M12 3C7.46 3 3.34 4.69.12 7.46l1.8 2.4A14.9 14.9 0 0112 6c3.84 0 7.36 1.44 10.08 3.86l1.8-2.4A17.9 17.9 0 0012 3z" /></>
                : <path d="M12 2L1 21h22L12 2zm1 15h-2v-2h2v2zm0-4h-2V9h2v4z" />
              }
            </svg>
            <span className="text-xs font-bold">{ok ? 'เชื่อมต่อแล้ว' : connected ? 'ฐานข้อมูลขัดข้อง' : 'ขาดการเชื่อมต่อ'}</span>
            {checkedAt && <span className="text-xs">ข้อมูล ณ {checkedAt} น.</span>}
          </div>
        </div>
      </div>

      {/* ข้อมูลบนจอไม่สด — บอกให้ชัด ไม่ให้เข้าใจว่าไม่มีคนรอ */}
      {!ok && (
        <div className="mb-3 rounded-xl bg-red-600 px-4 py-2 text-center text-base font-bold text-white">
          {connected ? 'อ่านฐานข้อมูลไม่ได้' : 'ติดต่อ server ไม่ได้'} — รายการด้านล่างเป็นข้อมูลเก่า
          {checkedAt && <> ณ {checkedAt} น.</>} อาจไม่ตรงกับปัจจุบัน
        </div>
      )}
      {soundBlocked && (
        <div className="mb-3 rounded-xl bg-purple-600 px-4 py-2 text-center text-base font-bold text-white">
          🔇 เสียงยังไม่ดัง — แตะหน้าจอ 1 ครั้งเพื่อเปิดเสียงแจ้งเตือน
        </div>
      )}

      <div className="grid grid-cols-2 gap-3">
        {/* ซ้าย: เพิ่งครบรอบ — ตัวใหม่สุดอยู่บน กระพริบ + เสียง แล้วค้างไว้ตาม NEXT_PUBLIC_RECENT_HOLD */}
        <div ref={recentRef} className="flex flex-col gap-2 h-[calc(100vh-100px)] overflow-y-auto">
          <div className="sticky top-0 z-10 flex items-center gap-2 rounded-xl bg-red-500 px-4 py-2">
            <h2 className="text-base font-bold text-white">🔔 เพิ่งครบรอบ</h2>
            <span className="rounded-full bg-white px-2.5 py-0.5 text-sm font-bold text-red-600">
              {recent.length} ราย
            </span>
          </div>
          {recent.length === 0 ? (
            <div className="flex flex-1 items-center justify-center rounded-2xl bg-white shadow-sm">
              <p className="text-xl text-gray-400">ยังไม่มีรายที่เพิ่งครบรอบ</p>
            </div>
          ) : (
            recent.map((a) => (
              <OPDAlertCard key={a.vn} alert={a} />
            ))
          )}
        </div>

        {/* ขวา: รอทั้งหมด — เรียงตามเวลาเปิดบัตร ไม่กระโดด */}
        <div className="flex flex-col gap-2 h-[calc(100vh-100px)] overflow-y-auto">
          <div className="sticky top-0 z-10 flex items-center gap-2 rounded-xl bg-amber-500 px-4 py-2">
            <h2 className="text-base font-bold text-white">⏰ รอคัดกรองเกินกำหนดทั้งหมด</h2>
            <span className="rounded-full bg-white px-2.5 py-0.5 text-sm font-bold text-amber-600">
              {alerts.length} ราย
            </span>
          </div>
          {alerts.length === 0 ? (
            <div className="flex flex-1 items-center justify-center rounded-2xl bg-white shadow-sm">
              <p className="text-xl text-gray-400">ไม่มีคนไข้นัดรอคัดกรองเกินกำหนด</p>
            </div>
          ) : (
            alerts.map((a) => (
              <OPDAlertCard key={a.vn} alert={a} />
            ))
          )}
        </div>
      </div>
    </div>
  )
}
