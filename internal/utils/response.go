package utils

import (
	"errors"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type ResponseError struct {
	Status  string      `json:"status"`
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Errors  interface{} `json:"errors,omitempty"`
}

type ResponseSuccess struct {
	Status  string      `json:"status"`
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

func JSONErrorResponse(c *gin.Context, code int, message string, errs ...interface{}) {
	resp := ResponseError{
		Status:  "error",
		Code:    code,
		Message: message,
	}
	if len(errs) > 0 {
		resp.Errors = errs[0]
	}
	c.AbortWithStatusJSON(code, resp)
}

func JSONSuccessResponse(c *gin.Context, code int, data interface{}, message ...string) {
	resp := ResponseSuccess{
		Status: "success",
		Code:   code,
		Data:   data,
	}
	if len(message) > 0 {
		resp.Message = message[0]
	} else {
		switch code {
		case 200:
			resp.Message = "ok"
		case 201:
			resp.Message = "created"
		case 204:
			resp.Message = "no content"
		default:
			resp.Message = "success"
		}
	}
	c.JSON(code, resp)
}

func HandleDatabaseError(err error) (string, int) {
	if err == nil {
		return "", 0
	}

	errMsg := err.Error()
	
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "data not found", 404
	}

	if strings.Contains(errMsg, "duplicate key value violates unique constraint") {
		if strings.Contains(errMsg, "users_username_key") {
			return "username already exists", 400
		}
		return "data already exists in the system", 400
	}

	if strings.Contains(errMsg, "Duplicate entry") {
		if strings.Contains(errMsg, "username") {
			return "username already exists", 400
		}
		return "data already exists in the system", 400
	}

	if strings.Contains(errMsg, "violates foreign key constraint") {
		return "related data not found", 400
	}

	if strings.Contains(errMsg, "violates not-null constraint") {
		return "data is required", 400
	}

	return "database error occurred", 500
}

func JSONDatabaseErrorResponse(c *gin.Context, err error) {
	message, code := HandleDatabaseError(err)
	JSONErrorResponse(c, code, message)
}

func JSONDatabaseErrorResponseWithLogger(c *gin.Context, err error, logger *zap.Logger) {
	logger.Error("database error occurred", zap.Error(err), zap.String("error_message", err.Error()))
	
	message, code := HandleDatabaseError(err)
	JSONErrorResponse(c, code, message)
} 