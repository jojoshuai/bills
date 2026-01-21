export interface BillResponse {
  electricity?: ElectricityData
  water?: WaterData
  gas?: GasData
  communications?: CommunicationsData
}

export interface ElectricityData {
  current: CurrentBill
  history: HistoryBill[]
}

export interface WaterData {
  current: CurrentBill
  history: HistoryBill[]
}

export interface GasData {
  current: CurrentBill
  history: HistoryBill[]
}

export interface CommunicationsData {
  mobile?: CommBill
  internet?: CommBill
}

export interface CurrentBill {
  usage_kwh?: number
  usage_m3?: number
  cost_yuan: number
  balance_yuan: number
}

export interface HistoryBill {
  month: string
  usage_kwh?: number
  usage_m3?: number
  cost_yuan: number
}

export interface CommBill {
  cost_yuan: number
  balance_yuan: number
}
