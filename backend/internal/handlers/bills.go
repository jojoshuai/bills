package handlers

import (
	"bills/internal/database"
	"bills/internal/repository"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type BillResponse struct {
	Electricity    *ElectricityData    `json:"electricity"`
	Water          *WaterData          `json:"water"`
	Gas            *GasData            `json:"gas"`
	Communications *CommunicationsData `json:"communications"`
}

type ElectricityData struct {
	Current *CurrentBill  `json:"current"`
	History []HistoryBill `json:"history"`
}

type WaterData struct {
	Current *CurrentBill  `json:"current"`
	History []HistoryBill `json:"history"`
}

type GasData struct {
	Current *CurrentBill  `json:"current"`
	History []HistoryBill `json:"history"`
}

type CommunicationsData struct {
	Mobile   *CommBill `json:"mobile"`
	Internet *CommBill `json:"internet"`
}

type CurrentBill struct {
	UsageKwh    float64 `json:"usage_kwh,omitempty"`
	UsageM3     float64 `json:"usage_m3,omitempty"`
	CostYuan    float64 `json:"cost_yuan"`
	BalanceYuan float64 `json:"balance_yuan"`
}

type HistoryBill struct {
	Month    string  `json:"month"`
	UsageKwh float64 `json:"usage_kwh,omitempty"`
	UsageM3  float64 `json:"usage_m3,omitempty"`
	CostYuan float64 `json:"cost_yuan"`
}

type CommBill struct {
	CostYuan    float64 `json:"cost_yuan"`
	BalanceYuan float64 `json:"balance_yuan"`
}

func GetBills(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		response := &BillResponse{}

		elecCurrent, err1 := repository.GetElectricityCurrent(db)
		elecHistory, _ := repository.GetElectricityHistory(db)
		if err1 == nil {
			response.Electricity = &ElectricityData{
				Current: &CurrentBill{
					UsageKwh:    elecCurrent.UsageKwh,
					CostYuan:    elecCurrent.CostYuan,
					BalanceYuan: elecCurrent.BalanceYuan,
				},
				History: convertElectricityHistory(elecHistory),
			}
		}

		waterCurrent, err2 := repository.GetWaterCurrent(db)
		waterHistory, _ := repository.GetWaterHistory(db)
		if err2 == nil {
			response.Water = &WaterData{
				Current: &CurrentBill{
					UsageM3:     waterCurrent.UsageM3,
					CostYuan:    waterCurrent.CostYuan,
					BalanceYuan: waterCurrent.BalanceYuan,
				},
				History: convertWaterHistory(waterHistory),
			}
		}

		gasCurrent, err3 := repository.GetGasCurrent(db)
		gasHistory, _ := repository.GetGasHistory(db)
		if err3 == nil {
			response.Gas = &GasData{
				Current: &CurrentBill{
					UsageM3:     gasCurrent.UsageM3,
					CostYuan:    gasCurrent.CostYuan,
					BalanceYuan: gasCurrent.BalanceYuan,
				},
				History: convertGasHistory(gasHistory),
			}
		}

		mobile, err4 := repository.GetMobile(db)
		if err4 == nil {
			response.Communications = &CommunicationsData{
				Mobile: &CommBill{
					CostYuan:    mobile.CostYuan,
					BalanceYuan: mobile.BalanceYuan,
				},
			}
		}

		internet, err5 := repository.GetInternet(db)
		if err5 == nil {
			if response.Communications == nil {
				response.Communications = &CommunicationsData{}
			}
			response.Communications.Internet = &CommBill{
				CostYuan:    internet.CostYuan,
				BalanceYuan: internet.BalanceYuan,
			}
		}

		c.JSON(http.StatusOK, response)
	}
}

func convertElectricityHistory(history []database.Electricity) []HistoryBill {
	result := make([]HistoryBill, len(history))
	for i, h := range history {
		result[i] = HistoryBill{
			Month:    h.Month,
			UsageKwh: h.UsageKwh,
			CostYuan: h.CostYuan,
		}
	}
	return result
}

func convertWaterHistory(history []database.Water) []HistoryBill {
	result := make([]HistoryBill, len(history))
	for i, h := range history {
		result[i] = HistoryBill{
			Month:    h.Month,
			UsageM3:  h.UsageM3,
			CostYuan: h.CostYuan,
		}
	}
	return result
}

func convertGasHistory(history []database.Gas) []HistoryBill {
	result := make([]HistoryBill, len(history))
	for i, h := range history {
		result[i] = HistoryBill{
			Month:    h.Month,
			UsageM3:  h.UsageM3,
			CostYuan: h.CostYuan,
		}
	}
	return result
}
