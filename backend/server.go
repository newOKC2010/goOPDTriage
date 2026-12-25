package main

import (
	"log"

	"opd/controller/cors"
	"opd/controller/handler"
	"opd/controller/middleware"
	opdSvc "opd/controller/service/opd"
	conn "opd/database"
	loadenv "opd/loadenv"

	"github.com/gofiber/fiber/v2"
)

func main() {
	port := loadenv.LoadPort()
	if port == "" {
		log.Fatal("PORT is not set")
	}

	conn.ConnectDB()
	opdSvc.EnsureMonitorTable()
	opdSvc.StartOPDTicker()

	app := fiber.New()
	cors.CorsConfig(app)
	middleware.IPAllow(app)

	opd := app.Group("/api/opd")
	opd.Get("/alerts", handler.OPDAlertSSE)
	opd.Get("/history", handler.OPDWaitHistory)

	log.Printf("OPD Alert Server started on port: %s", port)
	if err := app.Listen(":" + port); err != nil {
		log.Fatal(err)
	}
}
