package main

import (
  "fmt"
  "net/http"
  "github.com/go-playground/validator/v10" 
  "github.com/labstack/echo/v5"
  "github.com/labstack/echo/v5/middleware"
  "gorm.io/driver/postgres"
  "gorm.io/gorm"
)
type CustomValidator struct {
  validator *validator.Validate
}

// User represents the user domain model.
type User struct {
  ID uint `gorm:"primaryKey"`
  Name  string `json:"name" validate:"required"`
  Email string `json:"email" validate:"required,email"`
}

func (cv *CustomValidator) Validate(i any) error {
  if err := cv.validator.Struct(i); err != nil {
    // Optionally return the error to let each route control the status code.
    return echo.ErrBadRequest.Wrap(err)
  }
  return nil
}
// executeSomeBusinessLogic simulates running business operations on a User.
func executeSomeBusinessLogic(user User) {
  fmt.Printf("Executing business logic for user: %s (%s)\n", user.Name, user.Email)
}

func main() {
  dsn := "host=localhost user=gorm password=gorm dbname=gorm port=9920 sslmode=disable TimeZone=Asia/Shanghai"
  db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
    TranslateError: true,
  })
  if err != nil {
    log.Fatal("failed to connect database")
  }
  db.AutoMigrate(&User)
  e := echo.New()

  e.Use(middleware.RequestLogger())
  e.Use(middleware.Recover())

  e.GET("/", func(c *echo.Context) error {
    return c.JSON(http.StatusOK, map[string]string{"message": "Hello, World!"})
  })
  type UserDTO struct {
  Name  string `json:"name" form:"name" query:"name"`
  Email string `json:"email" form:"email" query:"email"`
  Password string `json:"password" form:"password" query:"password"`
}
 e.POST("/users", func(c *echo.Context) error {
    u := new(UserDTO)
    if err := c.Bind(u); err != nil {
      return err
    }
    if err := c.Validate(u); err != nil {
      return err
    }
    return c.JSON(http.StatusOK, u)
  })


  if err := e.Start(":800"); err != nil {
    e.Logger.Error("failed to start server", "error", err)
  }




}