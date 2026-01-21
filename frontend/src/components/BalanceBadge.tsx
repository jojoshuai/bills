interface Props {
  balance: number
}

export default function BalanceBadge({ balance }: Props) {
  const isPositive = balance >= 0
  return (
    <span className={`font-medium ${isPositive ? 'text-green-600' : 'text-red-600'}`}>
      {isPositive ? '' : ''}¥{balance.toFixed(2)}
    </span>
  )
}
