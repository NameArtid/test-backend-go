package controllers

import (
	"net/http"
	"test-back-go/config"
	"test-back-go/models"
	"test-back-go/services"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

// GET /commission/:id
func GetCommissionByID(c echo.Context) error {
	id := c.Param("id")
	var commission models.Commission

	if err := config.DB.First(&commission, "id = ?", id).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Commission not found"})
	}

	return c.JSON(http.StatusOK, commission)
}

// GET /commission/list
func ListCommissions(c echo.Context) error {
	var commissions []models.Commission

	if err := config.DB.Find(&commissions).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, commissions)
}

// POST /commission/distribute
func DistributeCommission(c echo.Context) error {
	var body struct {
		OrderID      string  `json:"order_id"`
		AffiliateID  string  `json:"affiliate_id"`
		ProductPrice float64 `json:"product_price"`
	}

	if err := c.Bind(&body); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	orderID, err := uuid.Parse(body.OrderID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid order_id"})
	}

	affiliateID, err := uuid.Parse(body.AffiliateID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid affiliate_id"})
	}

	if err := services.DistributeCommission(orderID, affiliateID, body.ProductPrice); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Commission distributed successfully"})
}
