package main

import (
	"api-motorista-veiculo/config"
	RouterDriver "api-motorista-veiculo/internal/driver/router"
	RouterVehicle "api-motorista-veiculo/internal/vehicle/router"
	"api-motorista-veiculo/pkg/common"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

func main() {
	log.Info().Msg("Server started")
	app := fiber.New()
	common.NewLogger()
	config.GlobalConfig.LoadVariables()

	RouterDriver.RegisterRoutes(app)
	RouterVehicle.RegisterRoutes(app)
	app.Listen(":8080")
}
