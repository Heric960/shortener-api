package main

import (
	"log"
	"os"
	"shortener/internal/handlers"
	"shortener/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	dsn := os.Getenv("DB_SOURCE")
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Falha ao conectar no banco de dados: ", err)
	}

	db.AutoMigrate(&models.URL{})

	rdb := redis.NewClient(&redis.Options{
		Addr: os.Getenv("REDIS_ADDR"),
	})

	h := &handlers.Handler{
		DB:    db,
		Redis: rdb,
	}

	r := gin.Default()

	r.StaticFile("/", "./index.html")
	r.POST("/shorten", h.ShortenURL)
	r.GET("/:id", h.GetURL)

	r.NoRoute(func(c *gin.Context) {
		if c.Request.URL.Path == "/favicon.ico" {
			c.AbortWithStatus(204)
			return
		}
	})

	log.Println("Servidor rodando na port 8080...")
	r.Run(":8080")

}
