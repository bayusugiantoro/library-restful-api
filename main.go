package main

import (
	"fmt"

	"library-restful-api/config"
	"library-restful-api/database"
	"library-restful-api/internal/routers"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	logger := config.SetupLogger()
	defer logger.Sync()

	config.LoadConfig(logger)

	ginMode := config.AppConfig.GetString("GIN_MODE")
	if ginMode == "" {
		ginMode = "debug"
	}
	gin.SetMode(ginMode)

	db := database.ConnectDB(logger)

	r := routers.SetupRouter(db, logger)

	port := config.AppConfig.GetString("APP_PORT")
	if port == "" {
		port = "8080" 
	}

	if err := r.Run(fmt.Sprintf(":%s", port)); err != nil {
		logger.Fatal("Failed to start server", zap.Error(err))
	}
}