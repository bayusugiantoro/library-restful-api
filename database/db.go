package database

import (
	"fmt"
	"library-restful-api/config"
	"library-restful-api/internal/models"

	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB(logger *zap.Logger) *gorm.DB {
	host := config.AppConfig.GetString("DB_HOST")
	user := config.AppConfig.GetString("DB_USER")
	password := config.AppConfig.GetString("DB_PASSWORD")
	dbname := config.AppConfig.GetString("DB_NAME")
	port := config.AppConfig.GetString("DB_PORT")
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable", host, user, password, dbname, port)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		logger.Fatal("failed to connect to database", zap.Error(err))
	}
	DB = db
	return db
}

func RunMigrations(db *gorm.DB, logger *zap.Logger) {
	if err := db.AutoMigrate(&models.Book{}, &models.User{}, &models.Borrow{}); err != nil {
		logger.Fatal("failed to migrate database", zap.Error(err))
	}
	logger.Info("database migration completed successfully")
}
