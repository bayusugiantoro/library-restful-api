package tests

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAuthRegister(t *testing.T) {
	TestSetup(t)

	t.Run("Register User Success", func(t *testing.T) {
		registerData := map[string]interface{}{
			"username": "testuser",
			"password": "password123",
			"role":     "user",
		}

		w := makeRequest(t, "POST", "/auth/register", registerData, "")
		
		assertSuccessResponse(t, w, http.StatusCreated)
		
		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		
		data := response["data"].(map[string]interface{})
		// Response hanya berisi token dan role, tidak ada username
		assert.Equal(t, "user", data["role"])
		assert.NotEmpty(t, data["token"])
		// Username tidak dikembalikan dalam response untuk keamanan
	})

	t.Run("Register Admin Success", func(t *testing.T) {
		registerData := map[string]interface{}{
			"username": "testadmin",
			"password": "password123",
			"role":     "admin",
		}

		w := makeRequest(t, "POST", "/auth/register", registerData, "")
		
		assertSuccessResponse(t, w, http.StatusCreated)
		
		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		
		data := response["data"].(map[string]interface{})
		// Response hanya berisi token dan role, tidak ada username
		assert.Equal(t, "admin", data["role"])
		assert.NotEmpty(t, data["token"])
		// Username tidak dikembalikan dalam response untuk keamanan
	})

	t.Run("Register Duplicate Username", func(t *testing.T) {
		// Register user pertama
		registerData1 := map[string]interface{}{
			"username": "duplicateuser",
			"password": "password123",
			"role":     "user",
		}
		makeRequest(t, "POST", "/auth/register", registerData1, "")

		// Register user dengan username yang sama
		registerData2 := map[string]interface{}{
			"username": "duplicateuser",
			"password": "password456",
			"role":     "user",
		}

		w := makeRequest(t, "POST", "/auth/register", registerData2, "")
		
		assertErrorResponse(t, w, http.StatusBadRequest, "username already exists")
	})

	t.Run("Register Invalid Username - Too Short", func(t *testing.T) {
		registerData := map[string]interface{}{
			"username": "ab", // Kurang dari 3 karakter
			"password": "password123",
			"role":     "user",
		}

		w := makeRequest(t, "POST", "/auth/register", registerData, "")
		
		assertValidationError(t, w, http.StatusBadRequest)
	})

	t.Run("Register Invalid Username - Too Long", func(t *testing.T) {
		registerData := map[string]interface{}{
			"username": "verylongusername123456789", // Lebih dari 20 karakter
			"password": "password123",
			"role":     "user",
		}

		w := makeRequest(t, "POST", "/auth/register", registerData, "")
		
		assertValidationError(t, w, http.StatusBadRequest)
	})

	t.Run("Register Invalid Username - Contains Space", func(t *testing.T) {
		registerData := map[string]interface{}{
			"username": "test user", // Mengandung spasi
			"password": "password123",
			"role":     "user",
		}

		w := makeRequest(t, "POST", "/auth/register", registerData, "")
		
		assertValidationError(t, w, http.StatusBadRequest)
	})

	t.Run("Register Invalid Username - Starts With Number", func(t *testing.T) {
		registerData := map[string]interface{}{
			"username": "1testuser", // Dimulai dengan angka
			"password": "password123",
			"role":     "user",
		}

		w := makeRequest(t, "POST", "/auth/register", registerData, "")
		
		assertValidationError(t, w, http.StatusBadRequest)
	})

	t.Run("Register Invalid Username - Ends With Dot", func(t *testing.T) {
		registerData := map[string]interface{}{
			"username": "testuser.", // Diakhiri dengan titik
			"password": "password123",
			"role":     "user",
		}

		w := makeRequest(t, "POST", "/auth/register", registerData, "")
		
		assertValidationError(t, w, http.StatusBadRequest)
	})

	t.Run("Register Invalid Username - Consecutive Symbols", func(t *testing.T) {
		registerData := map[string]interface{}{
			"username": "test__user", // Dua underscore berturut-turut
			"password": "password123",
			"role":     "user",
		}

		w := makeRequest(t, "POST", "/auth/register", registerData, "")
		
		assertValidationError(t, w, http.StatusBadRequest)
	})

	t.Run("Register Missing Required Fields", func(t *testing.T) {
		registerData := map[string]interface{}{
			"username": "testuser",
			// password dan role tidak ada
		}

		w := makeRequest(t, "POST", "/auth/register", registerData, "")
		
		assertValidationError(t, w, http.StatusBadRequest)
	})
}

func TestAuthLogin(t *testing.T) {
	TestSetup(t)

	// Setup: Register user untuk testing login
	registerData := map[string]interface{}{
		"username": "logintestuser",
		"password": "password123",
		"role":     "user",
	}
	makeRequest(t, "POST", "/auth/register", registerData, "")

	t.Run("Login Success", func(t *testing.T) {
		loginData := map[string]interface{}{
			"username": "logintestuser",
			"password": "password123",
			"role":     "user",
		}

		w := makeRequest(t, "POST", "/auth/login", loginData, "")
		
		assertSuccessResponse(t, w, http.StatusOK)
		
		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		
		data := response["data"].(map[string]interface{})
		assert.NotEmpty(t, data["token"])
		// Username tidak dikembalikan dalam response untuk keamanan
		assert.Equal(t, "user", data["role"])
	})

	t.Run("Login Wrong Password", func(t *testing.T) {
		loginData := map[string]interface{}{
			"username": "logintestuser",
			"password": "wrongpassword",
			"role":     "user",
		}

		w := makeRequest(t, "POST", "/auth/login", loginData, "")
		
		assertErrorResponse(t, w, http.StatusUnauthorized, "incorrect username or password")
	})

	t.Run("Login Non-existent User", func(t *testing.T) {
		loginData := map[string]interface{}{
			"username": "nonexistentuser",
			"password": "password123",
			"role":     "user",
		}

		w := makeRequest(t, "POST", "/auth/login", loginData, "")
		
		assertErrorResponse(t, w, http.StatusUnauthorized, "incorrect username or password")
	})

	t.Run("Login Missing Username", func(t *testing.T) {
		loginData := map[string]interface{}{
			"password": "password123",
			"role":     "user",
		}

		w := makeRequest(t, "POST", "/auth/login", loginData, "")
		
		assertValidationError(t, w, http.StatusBadRequest)
	})

	t.Run("Login Missing Password", func(t *testing.T) {
		loginData := map[string]interface{}{
			"username": "logintestuser",
			"role":     "user",
		}

		w := makeRequest(t, "POST", "/auth/login", loginData, "")
		
		assertValidationError(t, w, http.StatusBadRequest)
	})
}
