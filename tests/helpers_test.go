package tests

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"library-restful-api/config"
	"library-restful-api/internal/controllers"
	"library-restful-api/internal/models"
	"library-restful-api/internal/repositories"
	"library-restful-api/internal/routers"
	"library-restful-api/internal/services"
)

var (
	testDB     *gorm.DB
	testRouter *gin.Engine
)

// TestSetup inisialisasi database test dan router
func TestSetup(t *testing.T) {
	// Set GIN_MODE ke test
	gin.SetMode(gin.TestMode)

	// Setup config untuk test
	setupTestConfig(t)

	// Setup database test
	setupTestDatabase(t)
	
	// Setup router test
	setupTestRouter(t)
	
	// Cleanup database sebelum setiap test
	cleanupTestDatabase(t)
}

// setupTestConfig menginisialisasi konfigurasi untuk test
func setupTestConfig(t *testing.T) {
	// Set environment variables untuk test
	os.Setenv("JWT_SECRET", "test_jwt_secret_key_for_testing_purposes_only")
	os.Setenv("DB_HOST", "localhost")
	os.Setenv("DB_USER", "postgres")
	os.Setenv("DB_PASSWORD", "postgres")
	os.Setenv("DB_NAME", "library_test")
	os.Setenv("DB_PORT", "5432")
	os.Setenv("APP_PORT", "8080")
	os.Setenv("GIN_MODE", "test")
	
	// Load config
	logger := config.SetupLogger()
	config.LoadConfig(logger)
}

// setupTestDatabase membuat koneksi database test
func setupTestDatabase(t *testing.T) {
	// Gunakan database utama untuk testing (tidak disarankan untuk production)
	dsn := "host=localhost user=postgres password=postgres dbname=postgres port=5432 sslmode=disable TimeZone=Asia/Jakarta"
	
	var err error
	testDB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent), // Matikan log SQL untuk test
	})
	
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}

	// Auto migrate semua model
	err = testDB.AutoMigrate(&models.User{}, &models.Book{}, &models.Borrow{})
	if err != nil {
		t.Fatalf("Failed to migrate test database: %v", err)
	}
}

// setupTestRouter membuat router untuk testing
func setupTestRouter(t *testing.T) {
	// Setup repositories
	userRepo := repositories.NewUserRepository(testDB)
	bookRepo := repositories.NewBookRepository(testDB)
	borrowRepo := repositories.NewBorrowRepository(testDB)

	// Setup services
	userService := services.NewUserService(userRepo)
	bookService := services.NewBookService(bookRepo)
	borrowService := services.NewBorrowService(borrowRepo, bookRepo)

	// Setup logger untuk test
	logger := config.SetupLogger()

	// Setup controllers
	authController := controllers.NewAuthController(userService, logger)
	bookController := controllers.NewBookController(bookService, logger)
	borrowController := controllers.NewBorrowController(borrowService, logger)

	// Setup router
	testRouter = gin.New()
	testRouter.Use(gin.Recovery())

	// Setup routes
	routers.SetupTestRouter(testRouter, authController, bookController, borrowController)
}

// cleanupTestDatabase membersihkan data test
func cleanupTestDatabase(t *testing.T) {
	// Hapus semua data dari tabel (dalam urutan yang benar karena foreign key)
	testDB.Exec("DELETE FROM borrows")
	testDB.Exec("DELETE FROM books")
	testDB.Exec("DELETE FROM users")
	
	// Reset sequence untuk ID
	testDB.Exec("ALTER SEQUENCE users_id_seq RESTART WITH 1")
	testDB.Exec("ALTER SEQUENCE books_id_seq RESTART WITH 1")
	testDB.Exec("ALTER SEQUENCE borrows_id_seq RESTART WITH 1")
	
	// Log untuk debugging
	t.Logf("Database cleaned up successfully")
}

// createTestUser membuat user test dan mengembalikan data user
func createTestUser(t *testing.T, username, password, role string) *models.User {
	user := &models.User{
		Username: username,
		Password: password,
		Role:     role,
	}

	result := testDB.Create(user)
	assert.NoError(t, result.Error)
	
	// Clear password untuk response
	user.Password = ""
	return user
}

// createTestBook membuat book test dan mengembalikan data book
func createTestBook(t *testing.T, title, author, publisher, isbn string, year int, stock int) *models.Book {
	book := &models.Book{
		Title:     title,
		Author:    author,
		Publisher: publisher,
		ISBN:      isbn,
		Year:      year,
		Stok:      stock,
	}

	result := testDB.Create(book)
	assert.NoError(t, result.Error)
	
	return book
}

// createTestBorrow membuat borrow test dan mengembalikan data borrow
func createTestBorrow(t *testing.T, userID, bookID uint, startDate, endDate string) *models.Borrow {
	borrow := &models.Borrow{
		UserID:   userID,
		BookID:   bookID,
		StartDate: parseTime(startDate),
		EndDate:   parseTime(endDate),
		Returned: false,
	}

	result := testDB.Create(borrow)
	assert.NoError(t, result.Error)
	
	return borrow
}

// loginUser melakukan login dan mengembalikan token JWT
func loginUser(t *testing.T, username, password string) string {
	loginData := map[string]interface{}{
		"username": username,
		"password": password,
		"role":     "user", // Default role untuk login
	}

	jsonData, _ := json.Marshal(loginData)
	req := httptest.NewRequest("POST", "/auth/login", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)

	// Extract token dari response
	data := response["data"].(map[string]interface{})
	token := data["token"].(string)
	
	return token
}

// loginAdmin melakukan login admin dan mengembalikan token JWT
func loginAdmin(t *testing.T, username, password string) string {
	loginData := map[string]interface{}{
		"username": username,
		"password": password,
		"role":     "admin",
	}

	jsonData, _ := json.Marshal(loginData)
	req := httptest.NewRequest("POST", "/auth/login", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)

	// Extract token dari response
	data := response["data"].(map[string]interface{})
	token := data["token"].(string)
	
	return token
}

// makeRequest helper untuk membuat HTTP request dengan auth
func makeRequest(t *testing.T, method, path string, body interface{}, token string) *httptest.ResponseRecorder {
	var jsonData []byte
	var err error
	
	if body != nil {
		jsonData, err = json.Marshal(body)
		assert.NoError(t, err)
	}

	req := httptest.NewRequest(method, path, bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	w := httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)
	
	return w
}

// parseTime helper untuk parse string time
func parseTime(timeStr string) time.Time {
	t, err := time.Parse("2006-01-02", timeStr)
	if err != nil {
		log.Fatalf("Failed to parse time: %v", err)
	}
	return t
}

// assertSuccessResponse helper untuk assert response sukses
func assertSuccessResponse(t *testing.T, w *httptest.ResponseRecorder, expectedCode int) {
	assert.Equal(t, expectedCode, w.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	
	// Debug: print response untuk troubleshooting
	t.Logf("Response: %+v", response)
	
	assert.Equal(t, "success", response["status"])
	assert.NotEmpty(t, response["message"])
	assert.NotNil(t, response["data"])
}

// assertErrorResponse helper untuk assert response error
func assertErrorResponse(t *testing.T, w *httptest.ResponseRecorder, expectedCode int, expectedMessage string) {
	assert.Equal(t, expectedCode, w.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	
	assert.Equal(t, "error", response["status"])
	assert.Equal(t, float64(expectedCode), response["code"])
	assert.Contains(t, response["message"], expectedMessage)
}

// assertValidationError helper untuk assert validation error
func assertValidationError(t *testing.T, w *httptest.ResponseRecorder, expectedCode int) {
	assert.Equal(t, expectedCode, w.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	
	// Debug: print response untuk troubleshooting
	t.Logf("Validation Error Response: %+v", response)
	
	assert.Equal(t, "error", response["status"])
	assert.Equal(t, float64(expectedCode), response["code"])
	// Validation errors mungkin ada di message atau errors field
	assert.NotEmpty(t, response["message"])
}

// extractBookID helper untuk mengekstrak book ID dari response dengan aman
func extractBookID(t *testing.T, response *httptest.ResponseRecorder) float64 {
	var resp map[string]interface{}
	err := json.Unmarshal(response.Body.Bytes(), &resp)
	assert.NoError(t, err)
	
	data, ok := resp["data"].(map[string]interface{})
	assert.True(t, ok, "Response data should be a map")
	
	bookID, ok := data["id"].(float64)
	assert.True(t, ok, "Book ID should be a float64")
	
	return bookID
}
