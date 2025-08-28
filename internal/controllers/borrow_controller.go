package controllers

import (
	"net/http"
	"strconv"

	"library-restful-api/internal/services"
	"library-restful-api/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
)

type BorrowController struct {
	Service *services.BorrowService
	Logger  *zap.Logger
}

func NewBorrowController(service *services.BorrowService, logger *zap.Logger) *BorrowController {
	return &BorrowController{
		Service: service,
		Logger:  logger,
	}
}

type BorrowRequest struct {
	BookID uint `json:"book_id" binding:"required" validate:"required"`
	Days   int  `json:"days" binding:"required" validate:"required,borrow_days"`
}

func (bc *BorrowController) GetBorrows(c *gin.Context) {
	userID, ok := c.Get("user_id")
	if !ok {
		utils.JSONError(c, http.StatusUnauthorized, "not allowed")
		return
	}
	
	userRole, ok := c.Get("role")
	if !ok {
		utils.JSONError(c, http.StatusUnauthorized, "not allowed")
		return
	}

	userIDFloat, ok := userID.(float64)
	if !ok {
		utils.JSONError(c, http.StatusInternalServerError, "invalid user id format")
		return
	}
	
	userRoleStr, ok := userRole.(string)
	if !ok {
		utils.JSONError(c, http.StatusInternalServerError, "invalid role format")
		return
	}

	userIDUint := uint(userIDFloat)
	borrows, err := bc.Service.GetAllBorrows(&userIDUint, userRoleStr)
	if err != nil {
		bc.Logger.Error("failed to get borrows", zap.Error(err))
		utils.JSONDatabaseErrorResponseWithLogger(c, err, bc.Logger)
		return
	}
	utils.JSONSuccess(c, borrows)
}

func (bc *BorrowController) GetBorrowByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.JSONError(c, http.StatusBadRequest, "invalid borrow id")
		return
	}

	userID, ok := c.Get("user_id")
	if !ok {
		utils.JSONError(c, http.StatusUnauthorized, "not allowed")
		return
	}
	
	userRole, ok := c.Get("role")
	if !ok {
		utils.JSONError(c, http.StatusUnauthorized, "not allowed")
		return
	}

	userIDFloat, ok := userID.(float64)
	if !ok {
		utils.JSONError(c, http.StatusInternalServerError, "invalid user id format")
		return
	}
	
	userRoleStr, ok := userRole.(string)
	if !ok {
		utils.JSONError(c, http.StatusInternalServerError, "invalid role format")
		return
	}

	borrow, err := bc.Service.GetBorrowByID(uint(id), uint(userIDFloat), userRoleStr)
	if err != nil {
		bc.Logger.Error("failed to get borrow", zap.Error(err))
		if err.Error() == "not allowed to access other people's borrowing data" {
			utils.JSONError(c, http.StatusForbidden, err.Error())
			return
		}
		utils.JSONDatabaseErrorResponseWithLogger(c, err, bc.Logger)
		return
	}
	utils.JSONSuccess(c, borrow)
}

func (bc *BorrowController) CreateBorrow(c *gin.Context) {
	var req BorrowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, "invalid format JSON")
		return
	}

	userID, ok := c.Get("user_id")
	if !ok {
		utils.JSONError(c, http.StatusUnauthorized, "not allowed")
		return
	}

	userIDFloat, ok := userID.(float64)
	if !ok {
		utils.JSONError(c, http.StatusInternalServerError, "invalid user id format")
		return
	}

	if err := bc.Service.CreateBorrow(uint(userIDFloat), req.BookID, req.Days); err != nil {
		bc.Logger.Error("failed to create borrow", zap.Error(err))
		if err.Error() == "you are borrowing the same book and have not returned it" {
			utils.JSONError(c, http.StatusConflict, "you are borrowing the same book and have not returned it")
			return
		}
		if err.Error() == "empty book stock" {
			utils.JSONError(c, http.StatusConflict, "empty book stock")
			return
		}
		if _, ok := err.(*utils.ValidationError); ok {
			utils.JSONError(c, http.StatusBadRequest, err.Error())
			return
		}
		if validationErr, ok := err.(validator.ValidationErrors); ok {
			message := utils.ParseValidationError(validationErr)
			utils.JSONError(c, http.StatusBadRequest, message)
			return
		}
		utils.JSONDatabaseErrorResponseWithLogger(c, err, bc.Logger)
		return
	}
	utils.JSONCreated(c, gin.H{"message": "borrowing successfully created"})
}

func (bc *BorrowController) ReturnBorrow(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.JSONError(c, http.StatusBadRequest, "invalid borrowing id")
		return
	}

	userID, ok := c.Get("user_id")
	if !ok {
		utils.JSONError(c, http.StatusUnauthorized, "not allowed")
		return
	}
	
	userRole, ok := c.Get("role")
	if !ok {
		utils.JSONError(c, http.StatusUnauthorized, "not allowed")
		return
	}

	userIDFloat, ok := userID.(float64)
	if !ok {
		utils.JSONError(c, http.StatusInternalServerError, "invalid user id format")
		return
	}
	
	userRoleStr, ok := userRole.(string)
	if !ok {
		utils.JSONError(c, http.StatusInternalServerError, "invalid role format")
		return
	}
	
	if err := bc.Service.ReturnBorrow(uint(id), uint(userIDFloat), userRoleStr); err != nil {
		bc.Logger.Error("failed to return borrow", zap.Error(err))
		if err.Error() == "not allowed to return books borrowed by other people" {
			utils.JSONError(c, http.StatusForbidden, err.Error())
			return
		}
		utils.JSONDatabaseErrorResponseWithLogger(c, err, bc.Logger)
		return
	}
	utils.JSONSuccess(c, gin.H{"message": "the book has been successfully returned"})
}

func (bc *BorrowController) DeleteBorrow(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.JSONError(c, http.StatusBadRequest, "invalid borrowing id")
		return
	}
	
	userRole, ok := c.Get("role")
	if !ok {
		utils.JSONError(c, http.StatusUnauthorized, "not allowed")
		return
	}

	// Safe type assertion
	userRoleStr, ok := userRole.(string)
	if !ok {
		utils.JSONError(c, http.StatusInternalServerError, "Invalid role format")
		return
	}
	
	if err := bc.Service.DeleteBorrow(uint(id), userRoleStr); err != nil {
		bc.Logger.Error("Failed to delete borrow", zap.Error(err))
		// Cek apakah error permission
		if err.Error() == "hanya admin yang dapat menghapus data peminjaman" {
			utils.JSONError(c, http.StatusForbidden, err.Error())
			return
		}
		// Cek apakah error data tidak ditemukan
		if err.Error() == "data peminjaman tidak ditemukan" {
			utils.JSONError(c, http.StatusNotFound, err.Error())
			return
		}
		utils.JSONDatabaseErrorResponseWithLogger(c, err, bc.Logger)
		return
	}
	utils.JSONSuccess(c, gin.H{"message": "Data peminjaman berhasil dihapus secara permanen dari database"})
}

// GetUserHistory - User: Hanya data milik user login, termasuk yang sudah returned
func (bc *BorrowController) GetUserHistory(c *gin.Context) {
	userID, ok := c.Get("user_id")
	if !ok {
		utils.JSONError(c, http.StatusUnauthorized, "not allowed")
		return
	}
	
	userRole, ok := c.Get("role")
	if !ok {
		utils.JSONError(c, http.StatusUnauthorized, "not allowed")
		return
	}

	userIDFloat, ok := userID.(float64)
	if !ok {
		utils.JSONError(c, http.StatusInternalServerError, "invalid user ID format")
		return
	}
	
	userRoleStr, ok := userRole.(string)
	if !ok {
		utils.JSONError(c, http.StatusInternalServerError, "invalid role format")
		return
	}
	
	borrows, err := bc.Service.GetBorrowsByUserID(uint(userIDFloat), uint(userIDFloat), userRoleStr)
	if err != nil {
		bc.Logger.Error("failed to get user history", zap.Error(err))
		utils.JSONDatabaseErrorResponseWithLogger(c, err, bc.Logger)
		return
	}
	utils.JSONSuccess(c, borrows)
}

func (bc *BorrowController) FilterBorrows(c *gin.Context) {
	var userID *uint
	var bookID *uint
	var returned *bool

	if v := c.Query("user_id"); v != "" {
		if id, err := strconv.Atoi(v); err == nil {
			u := uint(id)
			userID = &u
		}
	}
	if v := c.Query("book_id"); v != "" {
		if id, err := strconv.Atoi(v); err == nil {
			b := uint(id)
			bookID = &b
		}
	}
	if v := c.Query("returned"); v != "" {
		if v == "true" {
			val := true
			returned = &val
		} else if v == "false" {
			val := false
			returned = &val
		}
	}
	
	currentUserID, ok := c.Get("user_id")
	if !ok {
		utils.JSONError(c, http.StatusUnauthorized, "not allowed")
		return
	}
	
	userRole, ok := c.Get("role")
	if !ok {
		utils.JSONError(c, http.StatusUnauthorized, "not allowed")
		return
	}

	currentUserIDFloat, ok := currentUserID.(float64)
	if !ok {
		utils.JSONError(c, http.StatusInternalServerError, "invalid user ID format")
		return
	}
	
	userRoleStr, ok := userRole.(string)
	if !ok {
		utils.JSONError(c, http.StatusInternalServerError, "invalid role format")
		return
	}
	
	borrows, err := bc.Service.GetBorrowsByFilter(userID, bookID, returned, uint(currentUserIDFloat), userRoleStr)
	if err != nil {
		bc.Logger.Error("failed to filter borrows", zap.Error(err))
		if err.Error() == "not allowed to access other people's borrowing data" {
			utils.JSONError(c, http.StatusForbidden, err.Error())
			return
		}
		utils.JSONDatabaseErrorResponseWithLogger(c, err, bc.Logger)
		return
	}
	utils.JSONSuccess(c, borrows)
} 