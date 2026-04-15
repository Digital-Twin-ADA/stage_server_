package main

import (
	"sync"
	"fmt"
	"github.com/gofiber/fiber/v2"
)

// SensorData matches the telemetry payload from KAN-2
type SensorData struct {
	SensorID string  `json:"sensor_id"`
	Value    float64 `json:"value"`
}

var (
	// sensorStore is the "In-memory data structure" mentioned in Jira
	sensorStore = make(map[string]float64)
	// mutex makes the map "Thread-safe" for high-concurrency
	mutex       sync.Mutex 
)

func main() {
	app := fiber.New()

	// Basic health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "online", "service": "Stage-Server-Andrei"})
	})

	// The main telemetry endpoint
	app.Post("/telemetry", func(c *fiber.Ctx) error {
		data := new(SensorData)
		if err := c.BodyParser(data); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid payload"})
		}

		// Thread-safe update
		mutex.Lock()
		sensorStore[data.SensorID] = data.Value
		mutex.Unlock()

		// Safety Threshold Evaluation (KAN-2 Requirement)
		if data.Value > 50.0 {
			fmt.Printf("⚠️  THRESHOLD ALERT | Sensor: %s | Value: %.2f | Action: Notifying Central Server...\n", data.SensorID, data.Value)
		}

		return c.JSON(fiber.Map{
			"message": "Telemetry received",
			"sensor":  data.SensorID,
		})
	})

	app.Listen(":3000")
}