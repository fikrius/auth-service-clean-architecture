package main

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	httpdelivery "auth-service/internal/delivery/http"
	"auth-service/internal/platform"
	"auth-service/internal/repo/gormrepo"
	"auth-service/internal/usecase"

	"gorm.io/gorm"
)

func seedUser(db *gorm.DB) {
	var count int64
	db.Model(&struct{ ID uint }{}).Count(&count) // quick hack
	// create a user if none exists (for demo)
	type User struct {
		ID       uint
		Email    string
		Password string
		Role     string
	}
	var u User
	if err := db.First(&u).Error; err != nil {
		pw, _ := bcrypt.GenerateFromPassword([]byte("secret123"), bcrypt.DefaultCost)
		db.Exec("INSERT INTO users (email,password,role) VALUES (?,?,?)", "alice@example.com", string(pw), "user")
		log.Println("created demo user alice@example.com / secret123")
	}
}

func main() {
	r := gin.Default()

	// config
	jwtSecret := "super-secret-change-me"
	accessTTL := time.Minute * 15
	refreshTTL := time.Hour * 24 * 7

	// platform
	db := platform.InitDB("auth_clean.db")
	seedUser(db)

	jwtSvc := platform.NewJWTService(jwtSecret, accessTTL)

	// repos (dependency injection)
	userRepo := gormrepo.NewUserRepoGorm(db)
	refreshRepo := gormrepo.NewRefreshRepoGorm(db)

	// usecase
	authUC := usecase.NewAuthUsecase(userRepo, refreshRepo, jwtSvc, refreshTTL)

	// delivery / handlers
	handler := httpdelivery.NewAuthHandler(authUC)
	handler.Register(r)

	// protected group example
	api := r.Group("/api")
	api.Use(httpdelivery.JwtMiddleware(jwtSvc))
	api.GET("/me", func(c *gin.Context) {
		claims, _ := c.Get("claims")
		c.JSON(http.StatusOK, gin.H{"claims": claims})
	})

	r.Run(":8080")
}
