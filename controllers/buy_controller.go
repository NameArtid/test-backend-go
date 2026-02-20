package controllers

import (
	"net/http"
	"test-back-go/config"
	"test-back-go/models"
	"test-back-go/services"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

// BuyProductByUser หัก balance ของ user + ลด stock + คำนวณ commission
func BuyProductByUser(c echo.Context) error {
	// รับ user id จาก param
	userID := c.Param("id")
	uid, err := uuid.Parse(userID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid user ID",
		})
	}

	// Bind JSON body
	var body struct {
		ProductID uuid.UUID `json:"product_id"`
		Quantity  int       `json:"quantity"`
	}
	if err := c.Bind(&body); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
	}

	// ตรวจสอบ quantity
	if body.Quantity <= 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Quantity must be greater than 0",
		})
	}

	// เรียกใช้ service
	orderID, total, err := services.BuyProduct(uid, body.ProductID, body.Quantity)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
	}

	// ดึง user ใหม่หลัง balance ถูกหัก
	var user models.User
	if err := config.DB.First(&user, "id = ?", uid).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to fetch updated user",
		})
	}

	// ส่ง response
	return c.JSON(http.StatusOK, map[string]interface{}{
		"message":    "Purchase success",
		"user_id":    user.ID,
		"order_id":   orderID,
		"product_id": body.ProductID,
		"quantity":   body.Quantity,
		"total":      total,
		"balance":    user.Balance,
	})
}
