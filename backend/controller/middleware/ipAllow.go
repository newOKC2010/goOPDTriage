package middleware

import (
	"log"
	"net/netip"

	loadenv "opd/loadenv"

	"github.com/gofiber/fiber/v2"
)

// IPAllow จำกัดเครื่องที่เรียก API ได้ตาม OPD_ALLOW_IPS (ว่าง = ไม่จำกัด)
func IPAllow(app fiber.Router) {
	allow := loadenv.LoadAllowIPs()
	if len(allow) == 0 {
		log.Println("[OPD] OPD_ALLOW_IPS ว่าง — ทุกเครื่องในเครือข่ายเรียก API ได้")
		return
	}
	log.Printf("[OPD] จำกัด API เฉพาะ %v", allow)
	app.Use(func(c *fiber.Ctx) error {
		if ip, err := netip.ParseAddr(c.IP()); err == nil {
			for _, p := range allow {
				if p.Contains(ip.Unmap()) {
					return c.Next()
				}
			}
		}
		log.Printf("[OPD] ปฏิเสธ %s %s", c.IP(), c.Path())
		return c.SendStatus(fiber.StatusForbidden)
	})
}
