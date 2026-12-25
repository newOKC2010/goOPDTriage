let audioCtx: AudioContext | null = null

export function getAudioCtx(): AudioContext {
  if (!audioCtx) audioCtx = new AudioContext()
  return audioCtx
}

// ให้ React รู้ว่า browser อนุญาตเสียงแล้วหรือยัง (state 'running')
export function subscribeAudio(cb: () => void) {
  const ctx = getAudioCtx()
  ctx.addEventListener('statechange', cb)
  return () => ctx.removeEventListener('statechange', cb)
}
export const audioRunning = () => getAudioCtx().state === 'running'

// stack 2 oscillator (หลัก + octave บน) + compressor เพื่อดันความดังสูงสุดโดยไม่แตก
function beep(ctx: AudioContext, freq: number, type: OscillatorType, start: number, dur: number) {
  const comp = ctx.createDynamicsCompressor()
  comp.threshold.value = -10
  comp.ratio.value = 20
  comp.connect(ctx.destination)

  const g = ctx.createGain()
  g.gain.setValueAtTime(3.0, start)
  g.gain.exponentialRampToValueAtTime(0.001, start + dur)
  g.connect(comp)

  for (const f of [freq, freq * 2]) {
    const osc = ctx.createOscillator()
    osc.type = type
    osc.frequency.value = f
    osc.connect(g)
    osc.start(start); osc.stop(start + dur)
  }
}

// เสียง OPD: sine 660Hz เบากว่า ER (square 880) beep 3 ครั้ง
export function playOPDBeep() {
  try {
    const ctx = getAudioCtx()
    // browser ยังไม่อนุญาตเสียง → ไม่ตั้งคิว beep (ไม่งั้นจะดังซ้อนกันทีเดียวตอนถูกปลดล็อก)
    if (ctx.state !== 'running') { ctx.resume(); return }
    const t = ctx.currentTime
    beep(ctx, 660, 'sine', t,        0.3)
    beep(ctx, 660, 'sine', t + 0.4,  0.3)
    beep(ctx, 660, 'sine', t + 0.8,  0.3)
  } catch {}
}
