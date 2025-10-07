package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/dipingowda/portfolio-tracker/internal/models"
	"github.com/dipingowda/portfolio-tracker/internal/services"
	"github.com/gin-gonic/gin"
)

type PortfolioHandler struct {
	svc     *services.PortfolioService
	fetcher services.PriceFetcher
}

func NewPortfolioHandler(s *services.PortfolioService, f services.PriceFetcher) *PortfolioHandler {
	return &PortfolioHandler{svc: s, fetcher: f}
}

func (h *PortfolioHandler) Healthz(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *PortfolioHandler) UpsertHolding(c *gin.Context) {
	var req models.Holding

	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := h.svc.UpsertHolding(ctx, req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *PortfolioHandler) GetPortfolio(c *gin.Context) {
	userID := c.Param("userId")
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	view, err := h.svc.PortfolioView(ctx, userID, h.fetcher)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, view)
}
