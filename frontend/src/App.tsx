import { useBills } from './hooks/useBills'
import BillCard from './components/BillCard'
import BalanceBadge from './components/BalanceBadge'
import { CommunicationsData } from './types'

function CommunicationsCard({ data }: { data: CommunicationsData | undefined }) {
  if (!data) {
    return (
      <div className="bg-white rounded-lg shadow p-4">
        <h2 className="text-lg font-semibold text-gray-800 mb-3">📱 通信</h2>
        <p className="text-gray-500 text-sm">暂无数据</p>
      </div>
    )
  }

  return (
    <div className="bg-white rounded-lg shadow p-4">
      <h2 className="text-lg font-semibold text-gray-800 mb-3">📱 通信</h2>
      <div className="space-y-2">
        {data.mobile && (
          <div className="flex justify-between py-1 text-sm">
            <span>📞 话费</span>
            <span>
              ¥{data.mobile.cost_yuan.toFixed(2)} | 余额: <BalanceBadge balance={data.mobile.balance_yuan} />
            </span>
          </div>
        )}
        {data.internet && (
          <div className="flex justify-between py-1 text-sm">
            <span>🌐 网费</span>
            <span>
              ¥{data.internet.cost_yuan.toFixed(2)} | 余额: <BalanceBadge balance={data.internet.balance_yuan} />
            </span>
          </div>
        )}
      </div>
    </div>
  )
}

function App() {
  const { data, loading, error } = useBills()

  if (loading) {
    return (
      <div className="min-h-screen bg-gray-50 flex items-center justify-center">
        <div className="text-gray-500 text-lg">加载中...</div>
      </div>
    )
  }

  if (error) {
    return (
      <div className="min-h-screen bg-gray-50 flex items-center justify-center">
        <div className="text-red-500 text-lg">{error}</div>
      </div>
    )
  }

  return (
    <div className="min-h-screen bg-gray-50 py-6 px-4">
      <h1 className="text-2xl font-bold text-center mb-6 text-gray-800">Bills</h1>
      <div className="max-w-7xl mx-auto grid grid-cols-1 md:grid-cols-2 gap-4">
        <BillCard title="⚡ 电力" data={data?.electricity} type="electricity" />
        <BillCard title="💧 水务" data={data?.water} type="water" />
        <BillCard title="🔥 燃气" data={data?.gas} type="gas" />
        <CommunicationsCard data={data?.communications} />
      </div>
    </div>
  )
}

export default App
