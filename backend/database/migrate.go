package database

import (
	"backend/models"

	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) {
	db.AutoMigrate(&models.Alert{}, &models.PredictionModel{}, &models.Prediction{}, &models.Pump{}, &models.User{})
}
