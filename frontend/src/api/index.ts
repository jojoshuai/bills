import axios from 'axios'
import { BillResponse } from '../types'

const api = axios.create({
  baseURL: import.meta.env.VITE_API_URL || '/api',
  timeout: 10000,
})

export async function fetchBills(): Promise<BillResponse> {
  const response = await api.get<BillResponse>('/bills')
  return response.data
}
