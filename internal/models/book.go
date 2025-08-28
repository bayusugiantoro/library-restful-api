package models

import (
	"time"

	"gorm.io/gorm"
)

type Book struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Title     string         `json:"title" validate:"required,min=1,max=200"`
	Author    string         `json:"author" validate:"required,min=1,max=100"`
	Publisher string         `json:"publisher" validate:"max=100"`
	Year      int            `json:"year" validate:"required,book_year"`
	ISBN      string         `gorm:"unique" json:"isbn" validate:"required,isbn"`
	Stok      int            `json:"stok" validate:"required,book_stock"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
} 