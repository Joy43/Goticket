package main

import (
	"net/http"
	"os/user"
	"github.com/labstack/echo"
)

func main() {
  e := echo.New()
  e.GET("/", func(c echo.Context) error {
    return c.String(http.StatusOK, "Hello, World!")
  })
  e.Validator = &CustomValidator{validator: validator.New()}
  userRepository := user.NewRepository(db)
  userService := user.NewService(userRepository)
  userHandler := user.NewHandler(userService)
  e.POST("/users", userHandler.CreateUser)
  if err := e.Start("8080"); err != nil {
    e.Logger.Fatal(err)
  }
}