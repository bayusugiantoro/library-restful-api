package models

import (
	"library-restful-api/internal/utils"
)

type User struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	Username string `gorm:"unique" json:"username" validate:"required,min=3,max=20,username"`
	Password string `json:"password,omitempty" validate:"required,min=6"`
	Role     string `json:"role" validate:"required,oneof=user admin"`
}

// ValidateUsername delegasi ke utils
func ValidateUsername(username string) bool {
	return utils.ValidateUsername(username)
}