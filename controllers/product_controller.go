package controllers

import (
	"net/http"
	"test-back-go/config"
	"test-back-go/models"

	"github.com/labstack/echo/v4"
)

// POST /product
func CreateProduct(c echo.Context) error {
	var body struct {
		Name     string  `json:"name"`
		Quantity int     `json:"quantity"`
		Price    float64 `json:"price"`
	}

	if err := c.Bind(&body); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if body.Name == "" || body.Quantity < 0 || body.Price < 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid product data"})
	}

	product := models.Product{
		Name:     body.Name,
		Quantity: body.Quantity,
		Price:    body.Price,
	}

	if err := config.DB.Create(&product).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusCreated, product)
}

// GET /product/list
func ListProducts(c echo.Context) error {
	var products []models.Product
	if err := config.DB.Find(&products).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, products)
}

// GET /product/:id
func GetProductByID(c echo.Context) error {
	id := c.Param("id")
	var product models.Product

	if err := config.DB.First(&product, "id = ?", id).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Product not found"})
	}

	return c.JSON(http.StatusOK, product)
}
