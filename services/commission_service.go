package services

import (
	"fmt"
	"test-back-go/config"
	"test-back-go/models"

	"github.com/google/uuid"
)

// CommissionRate ตาม flow
var CommissionRates = []float64{0.20, 0.15, 0.10, 0.05} // L1, L2, L3, L4

// DistributeCommission คำนวณและกระจายค่าคอมมิชัน
func DistributeCommission(orderID uuid.UUID, affiliateID uuid.UUID, productPrice float64) error {
	// หา affiliate chain
	var chain []models.Affiliate
	currentID := &affiliateID // ใช้ pointer

	for currentID != nil {
		var aff models.Affiliate
		if err := config.DB.First(&aff, "id = ?", *currentID).Error; err != nil {
			return fmt.Errorf("affiliate not found: %v", err)
		}
		chain = append(chain, aff)

		// assign parent
		currentID = aff.MasterAffiliate // อันนี้เป็น *uuid.UUID อยู่แล้ว
	}

	// คำนวณ commission ตามลำดับ
	for i, aff := range chain {
		if i >= len(CommissionRates) {
			break // เกินระดับที่ support
		}

		commission := CommissionRates[i] * productPrice

		// update balance
		aff.Balance += commission
		if err := config.DB.Save(&aff).Error; err != nil {
			return err
		}

		// save commission record
		newCommission := models.Commission{
			ID:          uuid.New(),
			OrderID:     orderID,
			AffiliateID: aff.ID,
			Amount:      commission,
		}
		if err := config.DB.Create(&newCommission).Error; err != nil {
			return err
		}
	}

	return nil
}
