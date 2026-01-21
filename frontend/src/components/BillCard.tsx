import BalanceBadge from './BalanceBadge'
import UsageChart from './UsageChart'
import { ElectricityData, WaterData, GasData } from '../types'

interface Props {
  title: string
  data: ElectricityData | WaterData | GasData | undefined
  type: 'electricity' | 'water' | 'gas'
}

export default function BillCard({ title, data, type }: Props) {
  if (!data) {
    return (
      <div className="bg-white rounded-lg shadow p-4">
        <h2 className="text-lg font-semibold text-gray-800 mb-3">{title}</h2>
        <p className="text-gray-500 text-sm">暂无数据</p>
      </div>
    )
  }

  const usageLabel = type === 'electricity' ? '用量 (kWh)' : '用量 (m³)'
  const usageKey = type === 'electricity' ? 'usage_kwh' : 'usage_m3'

  return (
    <div className="bg-white rounded-lg shadow p-4">
      <h2 className="text-lg font-semibold text-gray-800 mb-3">{title}</h2>
      
      <div className="flex flex-wrap gap-4 text-sm mb-3">
        <div className="min-w-0">
          <span className="text-gray-600 text-xs">{usageLabel}</span>
          <p className="font-bold text-gray-900 text-base">
            {data.current.usage_kwh?.toFixed(0) || data.current.usage_m3?.toFixed(1) || '-'}
          </p>
        </div>
        <div className="min-w-0">
          <span className="text-gray-600 text-xs">当月费用</span>
          <p className="font-bold text-gray-900 text-base">¥{data.current.cost_yuan.toFixed(2)}</p>
        </div>
        <div className="min-w-0">
          <span className="text-gray-600 text-xs">账户余额</span>
          <p className="font-bold text-base"><BalanceBadge balance={data.current.balance_yuan} /></p>
        </div>
      </div>

      <UsageChart data={data.history} usageKey={usageKey} label={usageLabel} />
    </div>
  )
}
