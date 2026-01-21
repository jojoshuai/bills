import { useMemo, useState } from 'react'
import { Line, Bar } from 'react-chartjs-2'
import {
  Chart as ChartJS,
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  BarElement,
  Title,
  Tooltip,
  Legend,
} from 'chart.js'
import { HistoryBill } from '../types'

ChartJS.register(
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  BarElement,
  Title,
  Tooltip,
  Legend
)

interface Props {
  data: HistoryBill[]
  usageKey: 'usage_kwh' | 'usage_m3'
  label: string
}

export default function UsageChart({ data, usageKey, label }: Props) {
  const [chartType, setChartType] = useState<'line' | 'bar'>('line')
  
  const chartData = useMemo(() => {
    const labels = data.map(d => d.month.slice(2))
    const values = data.map(d => d[usageKey] || 0)
    
    return {
      labels,
      datasets: [
        {
          label,
          data: values,
          borderColor: '#3b82f6',
          backgroundColor: chartType === 'bar' ? '#93c5fd' : 'transparent',
          tension: 0.3,
          pointRadius: 3,
          pointBackgroundColor: '#3b82f6',
        },
      ],
    }
  }, [data, usageKey, label, chartType])
  
  const options = {
    responsive: true,
    maintainAspectRatio: false,
    plugins: {
      legend: {
        display: false,
      },
    },
    scales: {
      y: {
        beginAtZero: true,
        ticks: {
          font: { size: 10 },
        },
      },
      x: {
        ticks: {
          font: { size: 10 },
        },
      },
    },
  }
  
  return (
    <div className="mt-3">
      <div className="flex gap-2 mb-1 text-xs">
        <button
          onClick={() => setChartType('line')}
          className={`px-2 py-0.5 rounded ${chartType === 'line' ? 'bg-blue-100 text-blue-700 font-medium' : 'text-gray-600'}`}
        >
          📈 折线图
        </button>
        <button
          onClick={() => setChartType('bar')}
          className={`px-2 py-0.5 rounded ${chartType === 'bar' ? 'bg-blue-100 text-blue-700 font-medium' : 'text-gray-600'}`}
        >
          📊 柱状图
        </button>
      </div>
      <div className="h-32">
        {chartType === 'line' ? <Line data={chartData} options={options} /> : <Bar data={chartData} options={options} />}
      </div>
    </div>
  )
}
