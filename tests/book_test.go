package tests

import (
	"encoding/json"
	"net/http"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBookCRUD(t *testing.T) {
	TestSetup(t)

	// Setup: Register admin user untuk testing
	registerData := map[string]interface{}{
		"username": "bookadmin",
		"password": "password123",
		"role":     "admin",
	}
	makeRequest(t, "POST", "/auth/register", registerData, "")
	adminToken := loginAdmin(t, "bookadmin", "password123")

	// Setup: Register user biasa untuk testing
	userRegisterData := map[string]interface{}{
		"username": "bookuser",
		"password": "password123",
		"role":     "user",
	}
	makeRequest(t, "POST", "/auth/register", userRegisterData, "")
	userToken := loginUser(t, "bookuser", "password123")

	t.Run("Create Book Success", func(t *testing.T) {
		bookData := map[string]interface{}{
			"title":     "Test Book",
			"author":    "Test Author",
			"publisher": "Test Publisher",
			"isbn":      "1234567890",
			"year":      2023,
			"stok":      10,
		}

		w := makeRequest(t, "POST", "/library/books", bookData, adminToken)
		
		assertSuccessResponse(t, w, http.StatusCreated)
		
		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		
		data := response["data"].(map[string]interface{})
		assert.Equal(t, "Test Book", data["title"])
		assert.Equal(t, "Test Author", data["author"])
		assert.Equal(t, "Test Publisher", data["publisher"])
		assert.Equal(t, "1234567890", data["isbn"])
		assert.Equal(t, float64(2023), data["year"])
		assert.Equal(t, float64(10), data["stok"])
	})

	t.Run("Create Book Without Auth", func(t *testing.T) {
		bookData := map[string]interface{}{
			"title":     "Unauthorized Book",
			"author":    "Test Author",
			"publisher": "Test Publisher",
			"isbn":      "1234567891",
			"year":      2023,
			"stok":      10,
		}

		w := makeRequest(t, "POST", "/library/books", bookData, "")
		
		assertErrorResponse(t, w, http.StatusUnauthorized, "missing or invalid Authorization header")
	})

	t.Run("Create Book With User Role (Should Fail)", func(t *testing.T) {
		bookData := map[string]interface{}{
			"title":     "User Book",
			"author":    "Test Author",
			"publisher": "Test Publisher",
			"isbn":      "1234567892",
			"year":      2023,
			"stok":      10,
		}

		w := makeRequest(t, "POST", "/library/books", bookData, userToken)
		
		assertErrorResponse(t, w, http.StatusForbidden, "only admin can access")
	})

	t.Run("Create Book Invalid ISBN", func(t *testing.T) {
		bookData := map[string]interface{}{
			"title":     "Invalid ISBN Book",
			"author":    "Test Author",
			"publisher": "Test Publisher",
			"isbn":      "123", // Terlalu pendek
			"year":      2023,
			"stok":      10,
		}

		w := makeRequest(t, "POST", "/library/books", bookData, adminToken)
		
		assertValidationError(t, w, http.StatusBadRequest)
	})

	t.Run("Create Book Invalid Year", func(t *testing.T) {
		bookData := map[string]interface{}{
			"title":     "Invalid Year Book",
			"author":    "Test Author",
			"publisher": "Test Publisher",
			"isbn":      "1234567893",
			"year":      1800, // Terlalu lama
			"stok":      10,
		}

		w := makeRequest(t, "POST", "/library/books", bookData, adminToken)
		
		assertValidationError(t, w, http.StatusBadRequest)
	})

	t.Run("Create Book Negative Stock", func(t *testing.T) {
		bookData := map[string]interface{}{
			"title":     "Negative Stock Book",
			"author":    "Test Author",
			"publisher": "Test Publisher",
			"isbn":      "1234567894",
			"year":      2023,
			"stok":      -5, // Negatif
		}

		w := makeRequest(t, "POST", "/library/books", bookData, adminToken)
		
		assertValidationError(t, w, http.StatusBadRequest)
	})

	t.Run("Create Book Duplicate ISBN", func(t *testing.T) {
		// Create book pertama
		bookData1 := map[string]interface{}{
			"title":     "First Book",
			"author":    "Test Author",
			"publisher": "Test Publisher",
			"isbn":      "1234567895",
			"year":      2023,
			"stok":      10,
		}
		makeRequest(t, "POST", "/library/books", bookData1, adminToken)

		// Create book dengan ISBN yang sama
		bookData2 := map[string]interface{}{
			"title":     "Second Book",
			"author":    "Test Author",
			"publisher": "Test Publisher",
			"isbn":      "1234567895", // ISBN sama
			"year":      2023,
			"stok":      10,
		}

		w := makeRequest(t, "POST", "/library/books", bookData2, adminToken)
		
		assertErrorResponse(t, w, http.StatusBadRequest, "data already exists in the system")
	})

	t.Run("Get All Books Success", func(t *testing.T) {
		// Create beberapa buku terlebih dahulu
		bookData1 := map[string]interface{}{
			"title":     "Book 1",
			"author":    "Author 1",
			"publisher": "Publisher 1",
			"isbn":      "1234567896",
			"year":      2023,
			"stok":      5,
		}
		makeRequest(t, "POST", "/library/books", bookData1, adminToken)

		bookData2 := map[string]interface{}{
			"title":     "Book 2",
			"author":    "Author 2",
			"publisher": "Publisher 2",
			"isbn":      "1234567897",
			"year":      2022,
			"stok":      8,
		}
		makeRequest(t, "POST", "/library/books", bookData2, adminToken)

		// Test get all books
		w := makeRequest(t, "GET", "/library/books", nil, userToken)
		
		assertSuccessResponse(t, w, http.StatusOK)
		
		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		
		data := response["data"].([]interface{})
		assert.GreaterOrEqual(t, len(data), 2) // Minimal 2 buku
	})

	t.Run("Get Book By ID Success", func(t *testing.T) {
		// Create book untuk testing
		bookData := map[string]interface{}{
			"title":     "Get By ID Book",
			"author":    "Test Author",
			"publisher": "Test Publisher",
			"isbn":      "1234567898",
			"year":      2023,
			"stok":      10,
		}

		createResponse := makeRequest(t, "POST", "/library/books", bookData, adminToken)
		
		// Check if create was successful
		if createResponse.Code != http.StatusCreated {
			t.Logf("Create book failed with status: %d", createResponse.Code)
			var createResp map[string]interface{}
			json.Unmarshal(createResponse.Body.Bytes(), &createResp)
			t.Logf("Create response: %+v", createResp)
			t.FailNow()
		}
		
		bookID := extractBookID(t, createResponse)

		// Get book by ID
		w := makeRequest(t, "GET", "/library/books/"+strconv.FormatFloat(bookID, 'f', 0, 64), nil, userToken)
		
		assertSuccessResponse(t, w, http.StatusOK)
		
		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		
		data, ok := response["data"].(map[string]interface{})
		assert.True(t, ok, "Response data should be a map")
		assert.Equal(t, "Get By ID Book", data["title"])
		assert.Equal(t, bookID, data["id"])
	})

	t.Run("Get Book By ID Not Found", func(t *testing.T) {
		w := makeRequest(t, "GET", "/library/books/99999", nil, userToken)
		
		assertErrorResponse(t, w, http.StatusNotFound, "data not found")
	})

	t.Run("Update Book Success", func(t *testing.T) {
		// Create book untuk testing
		bookData := map[string]interface{}{
			"title":     "Original Title",
			"author":    "Original Author",
			"publisher": "Original Publisher",
			"isbn":      "1234567899",
			"year":      2023,
			"stok":      10,
		}

		createResponse := makeRequest(t, "POST", "/library/books", bookData, adminToken)
		bookID := extractBookID(t, createResponse)

		// Update book
		updateData := map[string]interface{}{
			"title":     "Updated Title",
			"author":    "Updated Author",
			"publisher": "Updated Publisher",
			"isbn":      "1234567900",
			"year":      2024,
			"stok":      15,
		}

		w := makeRequest(t, "PUT", "/library/books/"+strconv.FormatFloat(bookID, 'f', 0, 64), updateData, adminToken)
		
		assertSuccessResponse(t, w, http.StatusOK)
		
		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		
		data := response["data"].(map[string]interface{})
		assert.Equal(t, "Updated Title", data["title"])
		assert.Equal(t, "Updated Author", data["author"])
		assert.Equal(t, "Updated Publisher", data["publisher"])
		assert.Equal(t, "1234567900", data["isbn"])
		assert.Equal(t, float64(2024), data["year"])
		assert.Equal(t, float64(15), data["stok"])
	})

	t.Run("Update Book Not Found", func(t *testing.T) {
		updateData := map[string]interface{}{
			"title":     "Updated Title",
			"author":    "Updated Author",
			"publisher": "Updated Publisher",
			"isbn":      "1234567901",
			"year":      2024,
			"stok":      15,
		}

		w := makeRequest(t, "PUT", "/library/books/99999", updateData, adminToken)
		
		assertErrorResponse(t, w, http.StatusNotFound, "data not found")
	})

	t.Run("Update Book With User Role (Should Fail)", func(t *testing.T) {
		// Create book untuk testing
		bookData := map[string]interface{}{
			"title":     "User Update Book",
			"author":    "Test Author",
			"publisher": "Test Publisher",
			"isbn":      "1234567902",
			"year":      2023,
			"stok":      10,
		}

		createResponse := makeRequest(t, "POST", "/library/books", bookData, adminToken)
		bookID := extractBookID(t, createResponse)

		updateData := map[string]interface{}{
			"title":     "User Updated Title",
			"author":    "Test Author",
			"publisher": "Test Publisher",
			"isbn":      "1234567903",
			"year":      2023,
			"stok":      10,
		}

		w := makeRequest(t, "PUT", "/library/books/"+strconv.FormatFloat(bookID, 'f', 0, 64), updateData, userToken)
		
		assertErrorResponse(t, w, http.StatusForbidden, "only admin can access")
	})

	t.Run("Delete Book Success", func(t *testing.T) {
		// Create book untuk testing
		bookData := map[string]interface{}{
			"title":     "Delete Book",
			"author":    "Test Author",
			"publisher": "Test Publisher",
			"isbn":      "1234567904",
			"year":      2023,
			"stok":      10,
		}

		createResponse := makeRequest(t, "POST", "/library/books", bookData, adminToken)
		bookID := extractBookID(t, createResponse)

		// Delete book
		w := makeRequest(t, "DELETE", "/library/books/"+strconv.FormatFloat(bookID, 'f', 0, 64), nil, adminToken)
		
		assertSuccessResponse(t, w, http.StatusOK)
		
		// Verify book sudah dihapus
		getResponse := makeRequest(t, "GET", "/library/books/"+strconv.FormatFloat(bookID, 'f', 0, 64), nil, userToken)
		assertErrorResponse(t, getResponse, http.StatusNotFound, "data not found")
	})

	t.Run("Delete Book Not Found", func(t *testing.T) {
		w := makeRequest(t, "DELETE", "/library/books/99999", nil, adminToken)
		
		assertErrorResponse(t, w, http.StatusNotFound, "data not found")
	})

	t.Run("Delete Book With User Role (Should Fail)", func(t *testing.T) {
		// Create book untuk testing
		bookData := map[string]interface{}{
			"title":     "User Delete Book",
			"author":    "Test Author",
			"publisher": "Test Publisher",
			"isbn":      "1234567905",
			"year":      2023,
			"stok":      10,
		}

		createResponse := makeRequest(t, "POST", "/library/books", bookData, adminToken)
		bookID := extractBookID(t, createResponse)

		w := makeRequest(t, "DELETE", "/library/books/"+strconv.FormatFloat(bookID, 'f', 0, 64), nil, userToken)
		
		assertErrorResponse(t, w, http.StatusForbidden, "only admin can access")
	})
}
