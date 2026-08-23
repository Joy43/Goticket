package user

import (
	"github.com/labstack/echo"
	"gorm.io/gorm"
)

func RegisterRoutes(e *echo.Echo, service *Service, db *gorm.DB) {
	handler := NewHandler(service, db)
    
}