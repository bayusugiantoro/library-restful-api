package models

import (
	"time"

	"gorm.io/gorm"
)

type Borrow struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	UserID     uint           `json:"user_id"`
	BookID     uint           `json:"book_id"`
	StartDate  time.Time      `json:"start_date"`
	EndDate    time.Time      `json:"end_date"`
	Returned   bool           `json:"returned"`
	ReturnedAt *time.Time     `json:"returned_at,omitempty"`
	User       User           `gorm:"foreignKey:UserID" json:"user"`
	Book       Book           `gorm:"foreignKey:BookID" json:"book"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}
