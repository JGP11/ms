import { NavLink } from 'react-router-dom'
import { ChartBarSquareIcon, RectangleStackIcon } from '@heroicons/react/24/outline'

const enlaces = [
  { to: '/posiciones', etiqueta: 'Posiciones', Icono: ChartBarSquareIcon },
  { to: '/partidos', etiqueta: 'Partidos del día', Icono: RectangleStackIcon },
]

export function NavBar() {
  return (
    <header className="flex items-center justify-between gap-6 bg-mlb-navy px-4 py-3 sm:px-6">
      <img src="/ms-logo-blanco.png" alt="MS" className="h-8 w-auto" />
      <nav className="flex gap-1 sm:gap-2">
        {enlaces.map(({ to, etiqueta, Icono }) => (
          <NavLink
            key={to}
            to={to}
            className={({ isActive }) =>
              [
                'flex items-center gap-2 rounded-lg px-3 py-2 text-sm font-medium transition-colors',
                isActive
                  ? 'bg-white text-mlb-navy'
                  : 'text-white/75 hover:bg-white/10 hover:text-white',
              ].join(' ')
            }
          >
            <Icono className="h-5 w-5" aria-hidden="true" />
            <span className="hidden sm:inline">{etiqueta}</span>
          </NavLink>
        ))}
      </nav>
    </header>
  )
}
