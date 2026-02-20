package models

import "github.com/google/uuid"

type Affiliate struct {
	ID              uuid.UUID  `json:"id" gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	Name            string     `json:"name"`
	MasterAffiliate *uuid.UUID `json:"master_affiliate" gorm:"type:uuid"` // nil ถ้าไม่มี master
	Balance         float64    `json:"balance"`
}
