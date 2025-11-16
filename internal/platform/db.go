package platform

import (
	"log"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"auth-service/internal/entity"
)

func InitDB(dsn string) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("db open: %v", err)
	}
	// automigrate
	db.AutoMigrate(&entity.User{}, &entity.RefreshToken{})
	return db
}
