package controllers

import (
	"net/http"
	"strconv"
	"test-back-go/config"
	"test-back-go/models"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

func ListUsers(c echo.Context) error {
	limitStr := c.QueryParam("limit")
	pageStr := c.QueryParam("page")

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 10
	}

	page, err := strconv.Atoi(pageStr)
	if err != nil || page <= 0 {
		page = 1
	}

	offset := (page - 1) * limit

	var users []models.User
	result := config.DB.Raw("SELECT id, username, balance, affiliate_id FROM users ORDER BY username LIMIT ? OFFSET ?", limit, offset).Scan(&users)
	if result.Error != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": result.Error.Error()})
	}

	// total count
	var totalCount int64
	config.DB.Raw("SELECT COUNT(*) FROM users").Scan(&totalCount)

	totalPage := (int(totalCount) + limit - 1) / limit

	return c.JSON(http.StatusOK, map[string]interface{}{
		"page":        page,
		"total_page":  totalPage,
		"count":       len(users),
		"total_count": totalCount,
		"data":        users,
	})
}

// GET /user/:id
func GetUserByID(c echo.Context) error {
	id := c.Param("id")

	var user models.User
	result := config.DB.Raw("SELECT id, username, balance, affiliate_id FROM users WHERE id = ?", id).Scan(&user)
	if result.Error != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": result.Error.Error()})
	}

	if user.ID == uuid.Nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "User not found"})
	}

	return c.JSON(http.StatusOK, user)
}

// POST /user
func CreateUser(c echo.Context) error {
	var body struct {
		Username    string     `json:"username"`
		AffiliateID *uuid.UUID `json:"affiliate_id"` // Optional
	}

	if err := c.Bind(&body); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if body.Username == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Username is required"})
	}

	// ตรวจสอบ Affiliate
	var affiliateExists bool
	if body.AffiliateID != nil {
		var affiliate models.Affiliate
		if err := config.DB.First(&affiliate, "id = ?", body.AffiliateID).Error; err != nil {
			// ถ้าไม่พบ Affiliate ให้ใช้ uuid.Nil
			affiliateExists = false
		} else {
			affiliateExists = true
		}
	}

	var affiliateID *uuid.UUID
	if body.AffiliateID != nil && affiliateExists {
		affiliateID = body.AffiliateID
	} else {
		affiliateID = nil
	}

	user := models.User{
		Username:    body.Username,
		Balance:     0,
		AffiliateID: affiliateID,
	}

	// สร้าง User
	if err := config.DB.Create(&user).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusCreated, user)
}

// PATCH /user/add/balance/:id
func AddUserBalance(c echo.Context) error {
	id := c.Param("id")
	var body struct {
		Amount float64 `json:"amount"`
	}

	if err := c.Bind(&body); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if body.Amount <= 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Amount must be greater than 0"})
	}

	var user models.User
	result := config.DB.First(&user, "id = ?", id)
	if result.Error != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": result.Error.Error()})
	}
	if user.ID == uuid.Nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "User not found"})
	}

	user.Balance += body.Amount
	if err := config.DB.Save(&user).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"user_id": user.ID,
		"balance": user.Balance,
	})
}

// PATCH /user/deduct/balance/:id
func DeductUserBalance(c echo.Context) error {
	id := c.Param("id")

	// Bind JSON body
	var body struct {
		Amount float64 `json:"amount"` // amount จาก request เท่านั้น
	}
	if err := c.Bind(&body); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
	}

	// ตรวจสอบ amount
	if body.Amount <= 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Amount must be greater than 0",
		})
	}

	// หา user
	var user models.User
	if err := config.DB.First(&user, "id = ?", id).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": "User not found",
		})
	}

	// ตรวจสอบ balance
	if user.Balance < body.Amount {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"error":           "Insufficient balance",
			"current_balance": user.Balance,
			"requested":       body.Amount,
		})
	}

	// Deduct balance โดยไม่ต้องมี field Amount ใน DB
	newBalance := user.Balance - body.Amount
	if err := config.DB.Model(&user).Update("balance", newBalance).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"user_id": user.ID,
		"balance": newBalance,
		"message": "Balance deducted successfully",
	})
}
