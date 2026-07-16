package main

import (
	"main/grades"
	"main/students"

	"github.com/gofiber/fiber/v3"
)

func main() {
	app := fiber.New()
	app.Route("/student" , students.RegisterRoutes)
	app.Route("/greades" , grades.RegisterRoutes)
	

	app.Listen(":3000")
}