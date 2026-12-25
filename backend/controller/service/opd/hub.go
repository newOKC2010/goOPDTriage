package opd

import (
	"sync"

	"opd/controller/utils"
)

type notifyHub struct {
	mu      sync.Mutex
	clients map[chan []utils.OPDAlert]struct{}
	last    []utils.OPDAlert // รายการล่าสุด ส่งให้ client ที่เพิ่ง connect
}

var Hub = &notifyHub{clients: make(map[chan []utils.OPDAlert]struct{})}

// Register เพิ่ม client และส่ง card ที่ค้างอยู่ให้ทันที (แบบไม่กระพริบ)
func (h *notifyHub) Register(ch chan []utils.OPDAlert) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.clients[ch] = struct{}{}
	snap := make([]utils.OPDAlert, len(h.last))
	for i, a := range h.last {
		a.Alert = false
		snap[i] = a
	}
	select {
	case ch <- snap:
	default:
	}
}

func (h *notifyHub) Unregister(ch chan []utils.OPDAlert) {
	h.mu.Lock()
	delete(h.clients, ch)
	h.mu.Unlock()
}

func (h *notifyHub) broadcast(alerts []utils.OPDAlert) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.last = alerts
	for ch := range h.clients {
		select {
		case ch <- alerts:
		default:
		}
	}
}
