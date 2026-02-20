package services

import (
	"fmt"
	"test-back-go/config"
	"test-back-go/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// CommissionRate ตาม flow L1-L4
var CommissionRate = []float64{0.20, 0.15, 0.10, 0.05}

// BuyProduct ทำการสั่งซื้อสินค้า และจัดการ balance + commission
func BuyProduct(userID uuid.UUID, productID uuid.UUID, quantity int) (uuid.UUID, float64, error) {
	// โหลด user
	var user models.User
	if err := config.DB.First(&user, "id = ?", userID).Error; err != nil {
		return uuid.Nil, 0, fmt.Errorf("user not found: %v", err)
	}

	// โหลด product
	var product models.Product
	if err := config.DB.First(&product, "id = ?", productID).Error; err != nil {
		return uuid.Nil, 0, fmt.Errorf("product not found: %v", err)
	}

	total := float64(quantity) * product.Price

	// เช็ค balance และ stock
	if user.Balance < total {
		return uuid.Nil, 0, fmt.Errorf("insufficient balance")
	}
	if product.Quantity < quantity {
		return uuid.Nil, 0, fmt.Errorf("not enough product quantity")
	}

	// เริ่ม transaction
	tx := config.DB.Begin()
	if tx.Error != nil {
		return uuid.Nil, 0, fmt.Errorf("failed to start transaction: %v", tx.Error)
	}

	// หัก stock
	product.Quantity -= quantity
	if err := tx.Save(&product).Error; err != nil {
		tx.Rollback()
		return uuid.Nil, 0, err
	}

	// หัก balance user
	user.Balance -= total
	if err := tx.Save(&user).Error; err != nil {
		tx.Rollback()
		return uuid.Nil, 0, err
	}

	// สร้าง orderID (แทน table orders)
	orderID := uuid.New()

	// ถ้า user มี affiliate → กระจาย commission
	if user.AffiliateID != nil {
		if err := distributeCommissionTx(tx, orderID, *user.AffiliateID, total); err != nil {
			tx.Rollback()
			return uuid.Nil, 0, err
		}
	}

	// commit transaction
	if err := tx.Commit().Error; err != nil {
		return uuid.Nil, 0, err
	}

	return orderID, total, nil
}

// distributeCommissionTx กระจายค่าคอมมิชัน (transaction เดียวกัน)
func distributeCommissionTx(tx *gorm.DB, orderID uuid.UUID, affiliateID uuid.UUID, productPrice float64) error {
	// หา affiliate chain
	var chain []models.Affiliate
	currentID := &affiliateID

	for currentID != nil {
		var aff models.Affiliate
		if err := tx.First(&aff, "id = ?", *currentID).Error; err != nil {
			return fmt.Errorf("affiliate not found: %v", err)
		}
		chain = append(chain, aff)
		currentID = aff.MasterAffiliate
	}

	// แจก commission ตามระดับ
	for i, aff := range chain {
		if i >= len(CommissionRate) {
			break
		}
		commission := CommissionRate[i] * productPrice

		// update balance
		aff.Balance += commission
		if err := tx.Save(&aff).Error; err != nil {
			return err
		}

		// insert commission record
		newCommission := models.Commission{
			ID:          uuid.New(),
			OrderID:     orderID,
			AffiliateID: aff.ID,
			Amount:      commission,
		}
		if err := tx.Create(&newCommission).Error; err != nil {
			return err
		}
	}

	return nil
}
