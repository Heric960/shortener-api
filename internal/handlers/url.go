package handlers

import (
	"context"
	"net/http"
	"shortener/internal/models"
	"time"

	"github.com/gin-gonic/gin"
	redis "github.com/redis/go-redis/v9"
	"github.com/teris-io/shortid"
	"gorm.io/gorm"
)

type Handler struct {
	DB    *gorm.DB
	Redis *redis.Client
}

var ctx = context.Background()

func (h *Handler) ShortenURL(c *gin.Context) {
	var input struct {
		URL string `json:"url" binding:"required,url"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "URL inválida"})
		return
	}

	id, err := shortid.Generate()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao gerar ID"})
		return
	}

	newURL := models.URL{ID: id, LongURL: input.URL}

	// Salva no Postgres
	if err := h.DB.Create(&newURL).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao salvar no banco"})
		return
	}

	// Salva no Redis (Cache)
	h.Redis.Set(ctx, id, input.URL, 24*time.Hour)

	c.JSON(http.StatusOK, gin.H{"short_url": "http://localhost:8080/" + id})
}

func (h *Handler) GetURL(c *gin.Context) {
	id := c.Param("id")

	// 1. Tenta buscar no Redis
	val, err := h.Redis.Get(ctx, id).Result()
	if err == nil {
		c.Redirect(http.StatusMovedPermanently, val)
		return
	}

	// 2. Busca no Postgres se não estiver no Redis
	var urlModel models.URL
	if err := h.DB.First(&urlModel, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Link não encontrado"})
		return // Importante: adicione o return aqui para não continuar a execução
	}

	// 3. Atualiza o Redis para a próxima busca ser mais rápida
	h.Redis.Set(ctx, id, urlModel.LongURL, 24*time.Hour)

	c.Redirect(http.StatusMovedPermanently, urlModel.LongURL)
}
