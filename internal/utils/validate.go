package utils

import (
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

func NewValidationError(message string) error {
	return &ValidationError{Message: message}
}

func ValidateUsername(username string) bool {
	if len(username) < 3 || len(username) > 20 {
		return false
	}
	if matched, _ := regexp.MatchString(`^[0-9._]`, username); matched {
		return false
	}
	if strings.HasSuffix(username, ".") || strings.HasSuffix(username, "_") {
		return false
	}
	if matched, _ := regexp.MatchString(`[._]{2,}`, username); matched {
		return false
	}
	if matched, _ := regexp.MatchString(`^[a-zA-Z0-9._]+$`, username); !matched {
		return false
	}
	if strings.Contains(username, " ") {
		return false
	}
	return true
}

func ValidateISBN(isbn string) bool {
	isbn = strings.ReplaceAll(isbn, " ", "")
	isbn = strings.ReplaceAll(isbn, "-", "")
	
	// Validasi sederhana: hanya 10-13 digit numerik
	if len(isbn) < 10 || len(isbn) > 13 {
		return false
	}
	
	// Cek apakah semua karakter adalah digit
	for _, char := range isbn {
		if char < '0' || char > '9' {
			return false
		}
	}
	
	return true
}

func validateISBN10(isbn string) bool {
	if len(isbn) != 10 {
		return false
	}
	
	sum := 0
	for i := 0; i < 9; i++ {
		digit, err := strconv.Atoi(string(isbn[i]))
		if err != nil {
			return false
		}
		sum += digit * (10 - i)
	}

	lastChar := string(isbn[9])
	if lastChar == "X" || lastChar == "x" {
		sum += 10
	} else {
		digit, err := strconv.Atoi(lastChar)
		if err != nil {
			return false
		}
		sum += digit
	}
	
	return sum%11 == 0
}

func validateISBN13(isbn string) bool {
	if len(isbn) != 13 {
		return false
	}
	
	sum := 0
	for i := 0; i < 12; i++ {
		digit, err := strconv.Atoi(string(isbn[i]))
		if err != nil {
			return false
		}
		if i%2 == 0 {
			sum += digit
		} else {
			sum += digit * 3
		}
	}
	
	lastDigit, err := strconv.Atoi(string(isbn[12]))
	if err != nil {
		return false
	}
	
	checkDigit := (10 - (sum % 10)) % 10
	return lastDigit == checkDigit
}

func ValidateBookYear(year int) bool {
	currentYear := time.Now().Year()
	// Lebih ketat: minimal tahun 1900, maksimal tahun sekarang + 1
	return year >= 1900 && year <= currentYear+1
}

func ValidateBookStock(stok int) bool {
	return stok >= 1 // Minimal 1 untuk membuat buku baru
}

func ValidateBorrowDays(days int) bool {
	return days >= 1 && days <= 30 
}

func ValidateBorrowDateRange(startDate, endDate time.Time) bool {
	if endDate.Before(startDate) || endDate.Equal(startDate) {
		return false
	}
	
	duration := endDate.Sub(startDate)
	maxDuration := 30 * 24 * time.Hour
	return duration <= maxDuration
}

func ValidateBorrowRequest(days int, startDate, endDate time.Time) error {
	if !ValidateBorrowDays(days) {
		return NewValidationError("invalid number of borrowing days (1-30 days)")
	}
	if !ValidateBorrowDateRange(startDate, endDate) {
		return NewValidationError("invalid borrowing date range")
	}
	return nil
}

func ValidateBookTitle(title string) bool {
	title = strings.TrimSpace(title)
	return len(title) >= 1 && len(title) <= 200
}

func ValidateBookAuthor(author string) bool {
	author = strings.TrimSpace(author)
	return len(author) >= 1 && len(author) <= 100
}

func ValidateBookPublisher(publisher string) bool {
	publisher = strings.TrimSpace(publisher)
	return len(publisher) <= 100 
}

func JSONError(c *gin.Context, status int, message string) {
	JSONErrorResponse(c, status, message, nil)
}

func JSONSuccess(c *gin.Context, data interface{}) {
	JSONSuccessResponse(c, http.StatusOK, data)
}

func JSONCreated(c *gin.Context, data interface{}) {
	JSONSuccessResponse(c, http.StatusCreated, data)
}

func ParseValidationError(err error) string {
	if errs, ok := err.(validator.ValidationErrors); ok {
		for _, e := range errs {
			switch e.Tag() {
			case "required":
				return e.Field() + " required "
			case "min":
				return e.Field() + " min " + e.Param() + " character "
			case "max":
				return e.Field() + " max " + e.Param() + " character "
			case "username":
				return "invalid username format"
			case "oneof":
				return e.Field() + " must be one of: " + e.Param()
			case "gte":
				return e.Field() + " must be greater than or equal to " + e.Param()
			case "lte":
				return e.Field() + " must be less than or equal to " + e.Param()
			case "isbn":
				return "invalid ISBN format"
			case "book_year":
				return "invalid book year"
			case "book_stock":
				return "invalid book stock"
			case "borrow_days":
				return "invalid number of borrwing days (1-30 days)"
			default:
				return "field " + e.Field() + " invalid "
			}
		}
	}
	return err.Error()
} 