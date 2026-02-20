package models

import "github.com/google/uuid"

type User struct {
	ID          uuid.UUID  `json:"id" gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	Username    string     `json:"username"`
	Balance     float64    `json:"balance"`
	AffiliateID *uuid.UUID `json:"affiliate_id"`
	Amount      float64    `json:"amount"`
}
