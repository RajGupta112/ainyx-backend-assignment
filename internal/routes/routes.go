package routes


import (
	"github.com/gofiber/fiber/v2"

	"user-api/internal/handler"
)



func SetupRoutes(
	app *fiber.App,
	handler *handler.UserHandler,

){


	app.Post(
		"/users",
		handler.CreateUser,
	)


	app.Get(
		"/users/:id",
		handler.GetUser,
	)


	app.Get(
		"/users",
		handler.GetUsers,
	)


	app.Delete(
		"/users/:id",
		handler.DeleteUser,
	)

	app.Put(
	"/users/:id",
	handler.UpdateUser,
)


}
