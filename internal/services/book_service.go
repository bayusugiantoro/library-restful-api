package services

import (
	"library-restful-api/internal/models"
	"library-restful-api/internal/repositories"
	"library-restful-api/internal/utils"

	"github.com/go-playground/validator/v10"
)

type BookService struct {
	Repo     *repositories.BookRepository
	validate *validator.Validate
}

func NewBookService(repo *repositories.BookRepository) *BookService {
	v := validator.New()
	
	v.RegisterValidation("isbn", func(fl validator.FieldLevel) bool {
		isbn := fl.Field().String()
		return utils.ValidateISBN(isbn)
	})
	
	v.RegisterValidation("book_year", func(fl validator.FieldLevel) bool {
		year := fl.Field().Int()
		return utils.ValidateBookYear(int(year))
	})
	
	v.RegisterValidation("book_stock", func(fl validator.FieldLevel) bool {
		stok := fl.Field().Int()
		return utils.ValidateBookStock(int(stok))
	})

	return &BookService{
		Repo:     repo,
		validate: v,
	}
}

func (s *BookService) GetAllBooks() ([]models.Book, error) {
	return s.Repo.FindAll()
}

func (s *BookService) GetBookByID(id uint) (models.Book, error) {
	return s.Repo.FindByID(id)
}

func (s *BookService) CreateBook(book *models.Book) error {
	if !utils.ValidateBookTitle(book.Title) {
		return utils.NewValidationError("invalid book title")
	}
	if !utils.ValidateBookAuthor(book.Author) {
		return utils.NewValidationError("author name is invalid")
	}
	if book.Publisher != "" && !utils.ValidateBookPublisher(book.Publisher) {
		return utils.NewValidationError("publisher name is invalid")
	}
	
	if err := s.validate.Struct(book); err != nil {
		return err
	}
	
	return s.Repo.Create(book)
}

func (s *BookService) UpdateBook(book *models.Book) error {
	if !utils.ValidateBookTitle(book.Title) {
		return utils.NewValidationError("invalid book title")
	}
	if !utils.ValidateBookAuthor(book.Author) {
		return utils.NewValidationError("author name is invalid")
	}
	if book.Publisher != "" && !utils.ValidateBookPublisher(book.Publisher) {
		return utils.NewValidationError("publisher name is invalid")
	}
	
	if err := s.validate.Struct(book); err != nil {
		return err
	}
	
	return s.Repo.Update(book)
}

func (s *BookService) DeleteBook(id uint) error {
	return s.Repo.Delete(id)
} 