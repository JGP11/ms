interface Props {
  racha: string
}

// Muestra la racha actual con color según sea ganadora o perdedora.
export function BadgeRacha({ racha }: Props) {
  if (!racha || racha === '—') {
    return <span className="text-text-disabled">—</span>
  }

  const ganadora = racha.startsWith('G')
  return (
    <span
      className={[
        'inline-block min-w-9 rounded-md px-2 py-0.5 text-center text-xs font-semibold tabular-nums',
        ganadora ? 'bg-win/10 text-win' : 'bg-loss/10 text-loss',
      ].join(' ')}
    >
      {racha}
    </span>
  )
}
