package services

import (
	"errors"
	"library-restful-api/internal/models"
	"library-restful-api/internal/repositories"
	"library-restful-api/internal/utils"
	"time"

	"github.com/go-playground/validator/v10"
)

type BorrowService struct {
	Repo         *repositories.BorrowRepository
	BookRepo     *repositories.BookRepository
	validate     *validator.Validate
}

func NewBorrowService(repo *repositories.BorrowRepository, bookRepo *repositories.BookRepository) *BorrowService {
	v := validator.New()
	
	v.RegisterValidation("borrow_days", func(fl validator.FieldLevel) bool {
		days := fl.Field().Int()
		return utils.ValidateBorrowDays(int(days))
	})

	return &BorrowService{
		Repo:     repo,
		BookRepo: bookRepo,
		validate: v,
	}
}

func (s *BorrowService) GetAllBorrows(userID *uint, userRole string) ([]models.Borrow, error) {
	if userRole == "admin" {
		return s.Repo.FindAll()
	}

	if userID != nil {
		return s.Repo.FindByUserID(*userID)
	}
	return []models.Borrow{}, nil
}

func (s *BorrowService) GetBorrowByID(id uint, currentUserID uint, userRole string) (models.Borrow, error) {
	borrow, err := s.Repo.FindByID(id)
	if err != nil {
		return borrow, err
	}
	
	if userRole != "admin" && borrow.UserID != currentUserID {
		return models.Borrow{}, errors.New("not allowed to access other people's borrowing data")
	}
	
	return borrow, nil
}

func (s *BorrowService) CreateBorrow(userID, bookID uint, days int) error {
	borrowReq := struct {
		Days int `validate:"required,borrow_days"`
	}{
		Days: days,
	}
	
	if err := s.validate.Struct(borrowReq); err != nil {
		return err
	}
	
	book, err := s.BookRepo.FindByID(bookID)
	if err != nil {
		return errors.New("book not found")
	}
	if book.Stok <= 0 {
		return errors.New("stock not found")
	}
	
	existingBorrows, err := s.Repo.FindByUserID(userID)
	if err != nil {
		return errors.New("failed to check previous borrowing")
	}
	
	for _, borrow := range existingBorrows {
		if borrow.BookID == bookID && !borrow.Returned {
			return errors.New("you are borrowing the same book and have not returned it")
		}
	}
	
	start := time.Now()
	end := time.Now().AddDate(0, 0, days)
	if !utils.ValidateBorrowDateRange(start, end) {
		return utils.NewValidationError("invalid borrowing date range")
	}
	
	book.Stok -= 1
	if err := s.BookRepo.Update(&book); err != nil {
		return errors.New("failed to update book stock")
	}

	borrow := &models.Borrow{
		UserID:    userID,
		BookID:    bookID,
		StartDate: start,
		EndDate:   end,
		Returned:  false,
	}
	return s.Repo.Create(borrow)
}

func (s *BorrowService) ReturnBorrow(id uint, currentUserID uint, userRole string) error {
	if userRole != "admin" {
		return errors.New("only admin can return books")
	}

	borrow, err := s.Repo.FindByID(id)
	if err != nil {
		return err
	}
	
	if borrow.Returned {
		return errors.New("the book has been returned")
	}
	
	book, err := s.BookRepo.FindByID(borrow.BookID)
	if err != nil {
		return errors.New("book not found")
	}
	book.Stok += 1
	if err := s.BookRepo.Update(&book); err != nil {
		return errors.New("failed to update book stock")
	}
	
	now := time.Now()
	borrow.Returned = true
	borrow.ReturnedAt = &now
	return s.Repo.Update(&borrow)
}

func (s *BorrowService) DeleteBorrow(id uint, userRole string) error {
	if userRole != "admin" {
		return errors.New("only admin can delete borrowing data")
	}
	
	_, err := s.Repo.FindByID(id)
	if err != nil {
		return errors.New("borrowing data not found")
	}
	
	return s.Repo.HardDelete(id)
}

func (s *BorrowService) GetBorrowsByUserID(userID uint, currentUserID uint, userRole string) ([]models.Borrow, error) {
	if userRole != "admin" && userID != currentUserID {
		return []models.Borrow{}, errors.New("not allowed to access other people's borrowing data")
	}
	return s.Repo.FindByUserID(userID)
}

func (s *BorrowService) GetBorrowsByFilter(userID *uint, bookID *uint, returned *bool, currentUserID uint, userRole string) ([]models.Borrow, error) {
	if userRole != "admin" {
		if userID != nil && *userID != currentUserID {
			return []models.Borrow{}, errors.New("not allowed to access other people's borrowing data")
		}
		userID = &currentUserID
	}
	
	return s.Repo.FindByFilter(userID, bookID, returned)
} 