package grades

import (
	"main/middleware"

	"github.com/gofiber/fiber/v3"
)

func RegisterRoutes(app fiber.Router) {
	api := app.Group("/grades")

	api.Get("/",middleware.Middleware, GetAllGrades)                      
	api.Get("/:id",middleware.Middleware, GetGradeByID)                   
	api.Post("/",middleware.Middleware, CreateGrade)                      
	api.Put("/:id",middleware.Middleware, UpdateGrade)                    
	api.Delete("/:id",middleware.Middleware, DeleteGrade)                 
	api.Get("/student/:studentId",middleware.Middleware, GetGradesByStudentID) 
}