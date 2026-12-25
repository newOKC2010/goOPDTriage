package opd

import (
	"sync"
	"time"

	"opd/controller/utils"
)

type notifyHub struct {
	mu      sync.Mutex
	clients map[chan utils.Snapshot]struct{}
	last    utils.Snapshot // รอบล่าสุด ส่งให้ client ที่เพิ่ง connect
}

var Hub = &notifyHub{
	clients: make(map[chan utils.Snapshot]struct{}),
	last:    utils.Snapshot{DBOk: true, Alerts: []utils.OPDAlert{}},
}

// quiet คืนสำเนารอบล่าสุดแบบไม่กระพริบ (ไม่ให้ card เดิมดังซ้ำ)
func (h *notifyHub) quiet() utils.Snapshot {
	snap := h.last
	snap.Alerts = make([]utils.OPDAlert, len(h.last.Alerts))
	for i, a := range h.last.Alerts {
		a.Alert = false
		snap.Alerts[i] = a
	}
	return snap
}

func (h *notifyHub) send(snap utils.Snapshot) {
	for ch := range h.clients {
		select {
		case ch <- snap:
		default:
		}
	}
}

// Register เพิ่ม client และส่ง card ที่ค้างอยู่ให้ทันที (แบบไม่กระพริบ)
func (h *notifyHub) Register(ch chan utils.Snapshot) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.clients[ch] = struct{}{}
	select {
	case ch <- h.quiet():
	default:
	}
}

func (h *notifyHub) Unregister(ch chan utils.Snapshot) {
	h.mu.Lock()
	delete(h.clients, ch)
	h.mu.Unlock()
}

func (h *notifyHub) broadcast(alerts []utils.OPDAlert) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.last = utils.Snapshot{DBOk: true, CheckedAt: time.Now().Format("15:04"), Alerts: alerts}
	h.send(h.last)
}

// broadcastDBError แจ้งจอว่ารอบนี้อ่านฐานไม่ได้ — card เป็นของรอบที่สำเร็จล่าสุด
func (h *notifyHub) broadcastDBError() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.last = h.quiet()
	h.last.DBOk = false
	h.send(h.last)
}
