package controllers

import (
	"net/http"
	"strconv"

	"library-restful-api/internal/models"
	"library-restful-api/internal/services"
	"library-restful-api/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
)

type BookController struct {
	Service *services.BookService
	Logger  *zap.Logger
}

func NewBookController(service *services.BookService, logger *zap.Logger) *BookController {
	return &BookController{
		Service: service,
		Logger:  logger,
	}
}

func (bc *BookController) GetBooks(c *gin.Context) {
	books, err := bc.Service.GetAllBooks()
	if err != nil {
		bc.Logger.Error("failed to get books", zap.Error(err))
		utils.JSONDatabaseErrorResponseWithLogger(c, err, bc.Logger)
		return
	}
	utils.JSONSuccess(c, books)
}

func (bc *BookController) GetBookByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.JSONError(c, http.StatusBadRequest, "invalid id book")
		return
	}
	book, err := bc.Service.GetBookByID(uint(id))
	if err != nil {
		bc.Logger.Error("book not found", zap.Error(err))
		utils.JSONDatabaseErrorResponseWithLogger(c, err, bc.Logger)
		return
	}
	utils.JSONSuccess(c, book)
}

func (bc *BookController) CreateBook(c *gin.Context) {
	var book models.Book
	if err := c.ShouldBindJSON(&book); err != nil {
		utils.JSONError(c, http.StatusBadRequest, "invalid format JSON")
		return
	}
	
	if err := bc.Service.CreateBook(&book); err != nil {
		if _, ok := err.(*utils.ValidationError); ok {
			utils.JSONError(c, http.StatusBadRequest, err.Error())
			return
		}
		if validationErr, ok := err.(validator.ValidationErrors); ok {
			message := utils.ParseValidationError(validationErr)
			utils.JSONError(c, http.StatusBadRequest, message)
			return
		}
		bc.Logger.Error("failed to create book", zap.Error(err))
		utils.JSONDatabaseErrorResponseWithLogger(c, err, bc.Logger)
		return
	}
	utils.JSONCreated(c, book)
}

func (bc *BookController) UpdateBook(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.JSONError(c, http.StatusBadRequest, "invalid id book")
		return
	}
	var book models.Book
	if err := c.ShouldBindJSON(&book); err != nil {
		utils.JSONError(c, http.StatusBadRequest, "invalid format JSON")
		return
	}
	book.ID = uint(id)
	
	if err := bc.Service.UpdateBook(&book); err != nil {
		if _, ok := err.(*utils.ValidationError); ok {
			utils.JSONError(c, http.StatusBadRequest, err.Error())
			return
		}
		if validationErr, ok := err.(validator.ValidationErrors); ok {
			message := utils.ParseValidationError(validationErr)
			utils.JSONError(c, http.StatusBadRequest, message)
			return
		}
		bc.Logger.Error("failed to update book", zap.Error(err))
		utils.JSONDatabaseErrorResponseWithLogger(c, err, bc.Logger)
		return
	}
	utils.JSONSuccess(c, book)
}

func (bc *BookController) DeleteBook(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.JSONError(c, http.StatusBadRequest, "invalid id book")
		return
	}
	if err := bc.Service.DeleteBook(uint(id)); err != nil {
		bc.Logger.Error("failed to delete book", zap.Error(err))
		utils.JSONDatabaseErrorResponseWithLogger(c, err, bc.Logger)
		return
	}
	utils.JSONSuccess(c, gin.H{"message": "the book has been successfully deleted"})
} 