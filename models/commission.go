package models

import "github.com/google/uuid"

type Commission struct {
	ID          uuid.UUID `json:"id" gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	OrderID     uuid.UUID `json:"order_id" gorm:"type:uuid;not null"`
	AffiliateID uuid.UUID `json:"affiliate_id" gorm:"type:uuid;not null"`
	Amount      float64   `json:"amount"`
}
