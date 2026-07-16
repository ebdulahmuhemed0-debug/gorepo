package students

import (
	"github.com/gofiber/fiber/v3"
	"strconv"

)
func MiddlewareS(c fiber.Ctx)error{
	id ,_ :=strconv.Atoi(c.Params("id"))
	for _,student := range StudentsDB {
		if student.ID == id {
			return c.Next()
		}
	}
	return c.Status(404).JSON("Not found")

}

func RegisterRoutes(app fiber.Router) {
	api := app.Group("/students")
	

	api.Get("/",MiddlewareS, GetAllStudents)       
	api.Get("/:id",MiddlewareS, GetStudentByID)    
	api.Post("/",MiddlewareS, CreateStudent)       
	api.Put("/:id",MiddlewareS, UpdateStudent)     
	api.Delete("/:id",MiddlewareS, DeleteStudent)  
}