package controllers

import (
	"net/http"
	"time"

	"library-restful-api/config"
	"library-restful-api/internal/models"
	"library-restful-api/internal/services"
	"library-restful-api/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/golang-jwt/jwt/v5"
	"go.uber.org/zap"
)

type AuthController struct {
	Service  *services.UserService
	Validate *validator.Validate
	Logger   *zap.Logger
}

func NewAuthController(service *services.UserService, logger *zap.Logger) *AuthController {
	v := validator.New()
	v.RegisterValidation("username", func(fl validator.FieldLevel) bool {
		username := fl.Field().String()
		return models.ValidateUsername(username)
	})
	
	return &AuthController{
		Service:  service,
		Validate: v,
		Logger:   logger,
	}
}

type AuthRequest struct {
	Username string `json:"username" validate:"required,username"`
	Password string `json:"password" validate:"required,min=6"`
	Role     string `json:"role" validate:"required,oneof=user admin"`
}

type AuthResponse struct {
	Token string `json:"token"`
	Role  string `json:"role"`
}

func (ac *AuthController) Register(c *gin.Context) {
	var req AuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONErrorResponse(c, http.StatusBadRequest, "invalid data format")
		return
	}
	if err := ac.Validate.Struct(req); err != nil {
		utils.JSONErrorResponse(c, http.StatusBadRequest, utils.ParseValidationError(err))
		return
	}
	user := &models.User{
		Username: req.Username,
		Password: req.Password,
		Role:     req.Role,
	}
	if err := ac.Service.Register(user); err != nil {
		ac.Logger.Error("register failed", zap.Error(err))
		utils.JSONDatabaseErrorResponseWithLogger(c, err, ac.Logger)
		return
	}
	token, err := generateJWT(user)
	if err != nil {
		ac.Logger.Error("JWT generation failed", zap.Error(err))
		utils.JSONErrorResponse(c, http.StatusInternalServerError, "failed create token")
		return
	}
	utils.JSONSuccessResponse(c, http.StatusCreated, gin.H{"token": token, "role": user.Role}, "registration successful")
}

func (ac *AuthController) Login(c *gin.Context) {
	var req AuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONErrorResponse(c, http.StatusBadRequest, "invalid data format")
		return
	}
	if err := ac.Validate.Struct(req); err != nil {
		utils.JSONErrorResponse(c, http.StatusBadRequest, utils.ParseValidationError(err))
		return
	}
	user, err := ac.Service.Login(req.Username, req.Password)
	if err != nil {
		ac.Logger.Error("login failed", zap.Error(err))
		utils.JSONErrorResponse(c, http.StatusUnauthorized, err.Error())
		return
	}
	token, err := generateJWT(user)
	if err != nil {
		ac.Logger.Error("JWT generation failed", zap.Error(err))
		utils.JSONErrorResponse(c, http.StatusInternalServerError, "failed create token")
		return
	}
	utils.JSONSuccessResponse(c, http.StatusOK, gin.H{"token": token, "role": user.Role}, "login successful")
}

func generateJWT(user *models.User) (string, error) {
	claims := jwt.MapClaims{
		"user_id": user.ID,
		"username": user.Username,
		"role": user.Role,
		"exp": time.Now().Add(time.Hour * 24).Unix(),
	}
	secret := config.AppConfig.GetString("JWT_SECRET")
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
} 