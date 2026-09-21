interface Props {
  onClick: () => void
}

// Botón para volver a pedir algo que falló. Acompaña a los mensajes de error.
export function BotonReintentar({ onClick }: Props) {
  return (
    <button
      type="button"
      onClick={onClick}
      className="mt-3 rounded-lg border border-mlb-navy px-3 py-1.5 text-sm font-medium text-mlb-navy transition-colors hover:bg-surface-secondary"
    >
      Reintentar
    </button>
  )
}
