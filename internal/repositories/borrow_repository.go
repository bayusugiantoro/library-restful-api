package repositories

import (
	"library-restful-api/internal/models"

	"gorm.io/gorm"
)

type BorrowRepository struct {
	DB *gorm.DB
}

func NewBorrowRepository(db *gorm.DB) *BorrowRepository {
	return &BorrowRepository{DB: db}
}

func (r *BorrowRepository) FindAll() ([]models.Borrow, error) {
	var borrows []models.Borrow
	err := r.DB.Preload("User").Preload("Book").Find(&borrows).Error
	return borrows, err
}

func (r *BorrowRepository) FindByID(id uint) (models.Borrow, error) {
	var borrow models.Borrow
	err := r.DB.Preload("User").Preload("Book").First(&borrow, id).Error
	return borrow, err
}

func (r *BorrowRepository) Create(borrow *models.Borrow) error {
	return r.DB.Create(borrow).Error
}

func (r *BorrowRepository) Update(borrow *models.Borrow) error {
	return r.DB.Save(borrow).Error
}

func (r *BorrowRepository) Delete(id uint) error {
	return r.DB.Unscoped().Delete(&models.Borrow{}, id).Error
}

func (r *BorrowRepository) HardDelete(id uint) error {
	return r.Delete(id)
}

func (r *BorrowRepository) FindByUserID(userID uint) ([]models.Borrow, error) {
	var borrows []models.Borrow
	err := r.DB.Preload("User").Preload("Book").Where("user_id = ?", userID).Find(&borrows).Error
	return borrows, err
}

func (r *BorrowRepository) FindByFilter(userID *uint, bookID *uint, returned *bool) ([]models.Borrow, error) {
	var borrows []models.Borrow

	db := r.DB.Preload("User").Preload("Book")
	if userID != nil {
		db = db.Where("user_id = ?", *userID)
	}
	if bookID != nil {
		db = db.Where("book_id = ?", *bookID)
	}
	if returned != nil {
		db = db.Where("returned = ?", *returned)
	}
	err := db.Find(&borrows).Error
	return borrows, err
} 