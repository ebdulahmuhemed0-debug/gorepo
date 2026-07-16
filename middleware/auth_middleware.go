package middleware

import(
	"github.com/gofiber/fiber/v3"
)

func Middleware(c fiber.Ctx)error{
	Auth:=c.Get("Authorization")

	if(Auth != "admin"){
		return c.Status(403).JSON(fiber.Map{
			"message":"UnAuthorization",
		})
	}
	return c.Next()
}