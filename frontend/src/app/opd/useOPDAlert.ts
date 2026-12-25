'use client'
import { useEffect, useRef, useState, useSyncExternalStore } from 'react'
import { API_ENDPOINTS } from '@/global/globalApi'
import { OPDAlert, OPDAlertCardData, OPDFilter, OPDSnapshot } from './TYPE'
import { audioRunning, getAudioCtx, playOPDBeep, subscribeAudio } from './audio'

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

// จำ filter + เสียงไว้ในเครื่อง (localStorage) — refresh/รีบูตจอแล้วกลับมาเป็นค่าเดิม
const KEY_FILTER = 'opd.filter'
const KEY_SOUND = 'opd.sound'
const prefListeners = new Set<() => void>()
const subscribePref = (cb: () => void) => { prefListeners.add(cb); return () => { prefListeners.delete(cb) } }
function setPref(key: string, value: string) {
  localStorage.setItem(key, value)
  prefListeners.forEach((cb) => cb())
}
function savedFilter(): OPDFilter {
  const f = localStorage.getItem(KEY_FILTER)
  return f === 'ncd' || f === 'general' ? f : 'all'
}
const savedSound = () => localStorage.getItem(KEY_SOUND) === '1'

function matchFilter(a: OPDAlert, f: OPDFilter) {
  return f === 'all' || (f === 'ncd' ? a.is_ncd : a.is_general)
}

export function useOPDAlert() {
  const [alerts, setAlerts] = useState<OPDAlertCardData[]>([]) // ทุกราย เรียงตามเวลาเปิดบัตร
  const [recent, setRecent] = useState<OPDAlertCardData[]>([]) // เพิ่งครบรอบ ตัวใหม่สุดอยู่บน
  const [connected, setConnected] = useState(false)
  const [dbOk, setDbOk] = useState(true)
  const [checkedAt, setCheckedAt] = useState('')
  const filter = useSyncExternalStore(subscribePref, savedFilter, () => 'all' as OPDFilter)
  const soundOn = useSyncExternalStore(subscribePref, savedSound, () => false)
  const audioOk = useSyncExternalStore(subscribeAudio, audioRunning, () => true)
  const soundBlocked = soundOn && !audioOk // เปิดเสียงไว้แต่ browser ยังไม่อนุญาต

  const localAlerts = useRef<Map<string, OPDAlertLocal>>(new Map())
  const esRef = useRef<EventSource | null>(null)
  const retryRef = useRef<ReturnType<typeof setTimeout> | null>(null)
  const beepRef = useRef<ReturnType<typeof setInterval> | null>(null)
  const destroyed = useRef(false)

  // sync localAlerts → state + เสียงดังเฉพาะตอนมี card กระพริบ
  function sync() {
    const now = Date.now()
    // กรองตาม filter ก่อน — ทั้ง card และเสียงใช้เฉพาะรายที่ผ่าน filter
    const f = savedFilter()
    const locals = Array.from(localAlerts.current.values())
      .filter((a) => matchFilter(a, f))
    // คอลัมน์ "รอทั้งหมด" ไม่กระพริบ — กระพริบเฉพาะคอลัมน์ "เพิ่งครบรอบ" จะได้ไม่ต้องเลื่อนหา
    setAlerts(locals.map((a) => ({ ...a, blinking: false })))
    setRecent(
      locals
        .filter((a) => a.recentUntil > now)
        .sort((a, b) => b.alertedAt - a.alertedAt)
        .map((a) => ({ ...a, blinking: a.alertUntil > now })),
    )

    const shouldBeep = savedSound() && locals.some((a) => a.alertUntil > now)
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
    setPref(KEY_SOUND, savedSound() ? '0' : '1')
    sync()
  }

  function setFilter(f: OPDFilter) {
    setPref(KEY_FILTER, f)
    sync()
  }

  // เสียงที่จำไว้ว่าเปิด: browser ไม่ให้เล่นเสียงก่อนมีคนแตะหน้าจอ
  // → ลองเปิดเอง ถ้าไม่ได้จอจะขึ้นแถบเตือน แล้วแตะ/กดปุ่มครั้งแรกตรงไหนก็ได้เสียงจะกลับมา
  useEffect(() => {
    if (!soundOn) return
    const unlock = () => { getAudioCtx().resume().catch(() => {}) }
    unlock()
    document.addEventListener('pointerdown', unlock)
    document.addEventListener('keydown', unlock)
    return () => {
      document.removeEventListener('pointerdown', unlock)
      document.removeEventListener('keydown', unlock)
    }
  }, [soundOn])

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
          const snap: OPDSnapshot = JSON.parse(e.data)
          const list = snap.alerts ?? []
          setDbOk(snap.db_ok)
          setCheckedAt(snap.checked_at)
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

  return { alerts, recent, connected, dbOk, checkedAt, soundOn, soundBlocked, toggleSound, filter, setFilter }
}
