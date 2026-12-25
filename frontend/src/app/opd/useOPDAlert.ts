'use client'
import { useEffect, useRef, useState } from 'react'
import { API_ENDPOINTS } from '@/global/globalApi'
import { OPDAlert, OPDAlertCardData, OPDFilter } from './TYPE'
import { getAudioCtx, playOPDBeep } from './audio'

// alertUntil  = เวลาที่หยุดกระพริบ + เสียง (0 = ไม่กระพริบ)
// recentUntil = เวลาที่หลุดจากคอลัมน์ "เพิ่งครบรอบ" (0 = ไม่อยู่ในคอลัมน์นั้น)
// alertedAt   = เวลาที่ถึงรอบแจ้งล่าสุด ใช้เรียงตัวใหม่สุดขึ้นบน
type OPDAlertLocal = OPDAlert & { alertUntil: number; recentUntil: number; alertedAt: number }

function parseDurationMs(s: string | undefined, fallback: number): number {
  if (!s) return fallback
  const n = parseInt(s)
  if (isNaN(n)) return fallback
  return s.endsWith('s') ? n * 1_000 : n * 60_000
}
const ALERT_MS = parseDurationMs(process.env.NEXT_PUBLIC_TIME_CARD, 60_000)
const RECENT_MS = parseDurationMs(process.env.NEXT_PUBLIC_RECENT_HOLD, 600_000)

export function useOPDAlert() {
  const [alerts, setAlerts] = useState<OPDAlertCardData[]>([]) // ทุกราย เรียงตามเวลาเปิดบัตร
  const [recent, setRecent] = useState<OPDAlertCardData[]>([]) // เพิ่งครบรอบ ตัวใหม่สุดอยู่บน
  const [connected, setConnected] = useState(false)
  const [soundOn, setSoundOn] = useState(false)
  const [filter, setFilterState] = useState<OPDFilter>('all')
  const filterRef = useRef<OPDFilter>('all')

  const localAlerts = useRef<Map<string, OPDAlertLocal>>(new Map())
  const esRef = useRef<EventSource | null>(null)
  const retryRef = useRef<ReturnType<typeof setTimeout> | null>(null)
  const beepRef = useRef<ReturnType<typeof setInterval> | null>(null)
  const destroyed = useRef(false)
  const soundOnRef = useRef(false)

  // sync localAlerts → state + เสียงดังเฉพาะตอนมี card กระพริบ
  function sync() {
    const now = Date.now()
    // กรองตาม filter ก่อน — ทั้ง card และเสียงใช้เฉพาะรายที่ผ่าน filter
    const f = filterRef.current
    const locals = Array.from(localAlerts.current.values())
      .filter((a) => f === 'all' || (f === 'ncd') === a.is_ncd)
    // คอลัมน์ "รอทั้งหมด" ไม่กระพริบ — กระพริบเฉพาะคอลัมน์ "เพิ่งครบรอบ" จะได้ไม่ต้องเลื่อนหา
    setAlerts(locals.map((a) => ({ ...a, blinking: false })))
    setRecent(
      locals
        .filter((a) => a.recentUntil > now)
        .sort((a, b) => b.alertedAt - a.alertedAt)
        .map((a) => ({ ...a, blinking: a.alertUntil > now })),
    )

    const shouldBeep = soundOnRef.current && locals.some((a) => a.alertUntil > now)
    if (shouldBeep && !beepRef.current) {
      playOPDBeep()
      beepRef.current = setInterval(playOPDBeep, 3000)
    } else if (!shouldBeep && beepRef.current) {
      clearInterval(beepRef.current)
      beepRef.current = null
    }
  }

  function toggleSound() {
    const ctx = getAudioCtx()
    if (ctx.state === 'suspended') ctx.resume()
    soundOnRef.current = !soundOnRef.current
    setSoundOn(soundOnRef.current)
    sync()
  }

  function setFilter(f: OPDFilter) {
    filterRef.current = f
    setFilterState(f)
    sync()
  }

  // SSE connection
  useEffect(() => {
    const url = API_ENDPOINTS.OPD.ALERTS_SSE
    if (!url) return
    destroyed.current = false

    function connect() {
      if (destroyed.current) return
      const es = new EventSource(url)
      esRef.current = es

      es.onopen = () => setConnected(true)

      es.onmessage = (e) => {
        if (!e.data || e.data.trim() === '') return
        try {
          // backend ส่ง card ที่ active ทั้งหมด — vn ที่ไม่อยู่ในรายการ = ลบ card
          const list: OPDAlert[] = JSON.parse(e.data) ?? []
          const now = Date.now()
          const next = new Map<string, OPDAlertLocal>()
          list.forEach((a) => {
            const prev = localAlerts.current.get(a.vn)
            next.set(a.vn, {
              ...a,
              alertUntil: a.alert ? now + ALERT_MS : (prev?.alertUntil ?? 0),
              recentUntil: a.alert ? now + RECENT_MS : (prev?.recentUntil ?? 0),
              alertedAt: a.alert ? now : (prev?.alertedAt ?? 0),
            })
          })
          localAlerts.current = next
          sync()
        } catch {}
      }

      es.onerror = () => {
        if (destroyed.current) return
        setConnected(false)
        es.close()
        retryRef.current = setTimeout(connect, 3000)
      }
    }

    connect()

    return () => {
      destroyed.current = true
      if (retryRef.current) clearTimeout(retryRef.current)
      if (beepRef.current) clearInterval(beepRef.current)
      beepRef.current = null
      esRef.current?.close()
    }
  }, [])

  // ครบ NEXT_PUBLIC_TIME_CARD → หยุดกระพริบ + เสียง / ครบ NEXT_PUBLIC_RECENT_HOLD → หลุดคอลัมน์เพิ่งครบรอบ
  useEffect(() => {
    const timer = setInterval(() => {
      const now = Date.now()
      let changed = false
      localAlerts.current.forEach((a) => {
        if (a.alertUntil && a.alertUntil <= now) {
          a.alertUntil = 0
          changed = true
        }
        if (a.recentUntil && a.recentUntil <= now) {
          a.recentUntil = 0
          changed = true
        }
      })
      if (changed) sync()
    }, 1000)
    return () => clearInterval(timer)
  }, [])

  return { alerts, recent, connected, soundOn, toggleSound, filter, setFilter }
}
