import { useEffect, useState } from 'react'
import { fetchBills } from '../api'
import { BillResponse } from '../types'

export function useBills() {
  const [data, setData] = useState<BillResponse | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    fetchBills()
      .then(setData)
      .catch(() => {
        setError('数据加载失败，请稍后重试')
      })
      .finally(() => {
        setLoading(false)
      })
  }, [])

  return { data, loading, error }
}
