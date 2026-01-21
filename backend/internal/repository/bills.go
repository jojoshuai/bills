package repository

import (
	"bills/internal/database"
	"time"

	"gorm.io/gorm"
)

func GetElectricityCurrent(db *gorm.DB) (database.Electricity, error) {
	var bill database.Electricity
	err := db.Order("created_at DESC").First(&bill).Error
	return bill, err
}

func GetElectricityHistory(db *gorm.DB) ([]database.Electricity, error) {
	var bills []database.Electricity
	err := db.Order("created_at DESC").Limit(12).Find(&bills).Error
	return bills, err
}

func GetWaterCurrent(db *gorm.DB) (database.Water, error) {
	var bill database.Water
	err := db.Order("created_at DESC").First(&bill).Error
	return bill, err
}

func GetWaterHistory(db *gorm.DB) ([]database.Water, error) {
	var bills []database.Water
	err := db.Order("created_at DESC").Limit(12).Find(&bills).Error
	return bills, err
}

func GetGasCurrent(db *gorm.DB) (database.Gas, error) {
	var bill database.Gas
	err := db.Order("created_at DESC").First(&bill).Error
	return bill, err
}

func GetGasHistory(db *gorm.DB) ([]database.Gas, error) {
	var bills []database.Gas
	err := db.Order("created_at DESC").Limit(12).Find(&bills).Error
	return bills, err
}

func GetMobile(db *gorm.DB) (database.Communication, error) {
	var comm database.Communication
	err := db.Where("type = ?", "mobile").First(&comm).Error
	return comm, err
}

func GetInternet(db *gorm.DB) (database.Communication, error) {
	var comm database.Communication
	err := db.Where("type = ?", "internet").First(&comm).Error
	return comm, err
}

func HasData(db *gorm.DB) bool {
	var count int64
	db.Model(&database.Electricity{}).Count(&count)
	return count > 0
}

func GetMonthsAgo(n int) string {
	return time.Now().AddDate(0, -n, 0).Format("2006-01")
}
