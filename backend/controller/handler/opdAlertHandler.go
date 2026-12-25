package handler

import (
	"bufio"
	"encoding/json"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/valyala/fasthttp"

	opdSvc "opd/controller/service/opd"
	"opd/controller/utils"
)

// OPDAlertSSE ส่ง alert แบบ real-time ผ่าน SSE
// รับ []OPDAlert สำเร็จรูปจาก service goroutine กลาง
func OPDAlertSSE(c *fiber.Ctx) error {
	c.Set("Content-Type", "text/event-stream")
	c.Set("Cache-Control", "no-cache")
	c.Set("Connection", "keep-alive")
	c.Set("Transfer-Encoding", "chunked")

	c.Context().SetBodyStreamWriter(fasthttp.StreamWriter(func(w *bufio.Writer) {
		ch := make(chan []utils.OPDAlert, 1)
		opdSvc.Hub.Register(ch)
		defer opdSvc.Hub.Unregister(ch)

		pingTicker := time.NewTicker(10 * time.Second)
		defer pingTicker.Stop()

		for {
			select {
			case alerts := <-ch:
				data, _ := json.Marshal(alerts)
				if _, err := fmt.Fprintf(w, "data: %s\n\n", data); err != nil {
					return
				}
				if err := w.Flush(); err != nil {
					return
				}
			case <-pingTicker.C:
				if _, err := fmt.Fprintf(w, ": ping\n\n"); err != nil {
					return
				}
				if err := w.Flush(); err != nil {
					return
				}
			}
		}
	}))
	return nil
}

// OPDWaitHistory GET /api/opd/history?days=N — log เวลารอย้อนหลัง (เอาไปทำ report)
func OPDWaitHistory(c *fiber.Ctx) error {
	days := c.QueryInt("days", 1)
	if days < 1 || days > 30 {
		days = 1
	}
	list, err := opdSvc.GetWaitHistory(days)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if list == nil {
		list = []utils.OPDWaitHistory{}
	}
	return c.JSON(list)
}
