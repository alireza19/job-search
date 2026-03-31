package db

import (
	"job-search/internal/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	logger "gorm.io/gorm/logger"
)

func Open(path string) (*gorm.DB, error) {
	return gorm.Open(sqlite.Open(path), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
}

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(&models.Job{})
}
