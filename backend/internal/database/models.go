package database

import (
	"time"
)

type Electricity struct {
	ID          uint   `gorm:"primaryKey"`
	Month       string `gorm:"uniqueIndex:idx_electricity_month;not null"`
	UsageKwh    float64
	CostYuan    float64
	BalanceYuan float64 `gorm:"default:0"`
	CreatedAt   time.Time
}

type Water struct {
	ID          uint   `gorm:"primaryKey"`
	Month       string `gorm:"uniqueIndex:idx_water_month;not null"`
	UsageM3     float64
	CostYuan    float64
	BalanceYuan float64 `gorm:"default:0"`
	CreatedAt   time.Time
}

type Gas struct {
	ID          uint   `gorm:"primaryKey"`
	Month       string `gorm:"uniqueIndex:idx_gas_month;not null"`
	UsageM3     float64
	CostYuan    float64
	BalanceYuan float64 `gorm:"default:0"`
	CreatedAt   time.Time
}

type Communication struct {
	ID          uint   `gorm:"primaryKey"`
	Type        string `gorm:"primaryKey"`
	CostYuan    float64
	BalanceYuan float64 `gorm:"default:0"`
	UpdatedAt   time.Time
}
