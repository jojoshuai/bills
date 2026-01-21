package seed

import (
	"bills/internal/database"
	"math/rand"
	"time"

	"gorm.io/gorm"
)

var (
	electricitySeasonal = []float64{1.2, 1.1, 0.9, 0.8, 0.7, 0.9, 1.3, 1.5, 0.9, 0.8, 1.0, 1.3}
	waterSeasonal       = []float64{0.8, 0.7, 0.9, 1.0, 1.3, 1.5, 1.6, 1.5, 1.2, 1.0, 0.9, 0.8}
	gasSeasonal         = []float64{1.5, 1.4, 1.1, 0.9, 0.7, 0.6, 0.5, 0.5, 0.7, 0.9, 1.2, 1.4}
)

func Seed(db *gorm.DB) {
	if HasData(db) {
		return
	}

	generateElectricity(db)
	generateWater(db)
	generateGas(db)
	generateCommunications(db)
}

func HasData(db *gorm.DB) bool {
	var count int64
	db.Raw("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='electricities'").Scan(&count)
	if count == 0 {
		return false
	}
	db.Model(&database.Electricity{}).Count(&count)
	return count > 0
}

func generateElectricity(db *gorm.DB) {
	baseUsage := 200.0
	for i := 0; i < 12; i++ {
		month := time.Now().AddDate(0, -11+i, 0)
		seasonal := electricitySeasonal[month.Month()-1]
		usage := baseUsage * seasonal * (0.9 + rand.Float64()*0.2)
		cost := usage * 0.55
		balance := -50.0 + rand.Float64()*100.0

		db.Create(&database.Electricity{
			Month:       month.Format("2006-01"),
			UsageKwh:    usage,
			CostYuan:    cost,
			BalanceYuan: balance,
		})
	}
}

func generateWater(db *gorm.DB) {
	baseUsage := 30.0
	for i := 0; i < 12; i++ {
		month := time.Now().AddDate(0, -11+i, 0)
		seasonal := waterSeasonal[month.Month()-1]
		usage := baseUsage * seasonal * (0.85 + rand.Float64()*0.3)
		cost := usage * 3.5
		balance := -30.0 + rand.Float64()*60.0

		db.Create(&database.Water{
			Month:       month.Format("2006-01"),
			UsageM3:     usage,
			CostYuan:    cost,
			BalanceYuan: balance,
		})
	}
}

func generateGas(db *gorm.DB) {
	baseUsage := 20.0
	for i := 0; i < 12; i++ {
		month := time.Now().AddDate(0, -11+i, 0)
		seasonal := gasSeasonal[month.Month()-1]
		usage := baseUsage * seasonal * (0.85 + rand.Float64()*0.3)
		cost := usage * 3.0
		balance := -20.0 + rand.Float64()*40.0

		db.Create(&database.Gas{
			Month:       month.Format("2006-01"),
			UsageM3:     usage,
			CostYuan:    cost,
			BalanceYuan: balance,
		})
	}
}

func generateCommunications(db *gorm.DB) {
	db.Create(&database.Communication{
		Type:        "mobile",
		CostYuan:    88.0,
		BalanceYuan: 32.0,
	})

	db.Create(&database.Communication{
		Type:        "internet",
		CostYuan:    129.0,
		BalanceYuan: 0.0,
	})
}
