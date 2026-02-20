package controllers

import (
	"net/http"
	"test-back-go/config"
	"test-back-go/models"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

// POST /affiliate
func CreateAffiliate(c echo.Context) error {
	var body struct {
		Name     string     `json:"name"`
		MasterID *uuid.UUID `json:"master_id"` // nil ถ้าไม่มี master
	}

	if err := c.Bind(&body); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if body.Name == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Name is required"})
	}

	affiliate := models.Affiliate{
		Name:            body.Name,
		MasterAffiliate: body.MasterID,
		Balance:         0,
	}

	if err := config.DB.Create(&affiliate).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusCreated, affiliate)
}

// GET /affiliate/list
func ListAffiliates(c echo.Context) error {
	var affiliates []models.Affiliate
	if err := config.DB.Find(&affiliates).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, affiliates)
}

// GET /affiliate/:id
func GetAffiliateByID(c echo.Context) error {
	id := c.Param("id")
	var affiliate models.Affiliate

	if err := config.DB.First(&affiliate, "id = ?", id).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Affiliate not found"})
	}

	return c.JSON(http.StatusOK, affiliate)
}
