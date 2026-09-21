import { Navigate, Route, Routes } from 'react-router-dom'
import { NavBar } from './components/NavBar'
import { PosicionesPage } from './pages/Posiciones'
import { PartidosDelDiaPage } from './pages/PartidosDelDia'

function App() {
  return (
    <div className="min-h-screen bg-bg-main text-text-main">
      <NavBar />
      <Routes>
        <Route path="/" element={<Navigate to="/posiciones" replace />} />
        <Route path="/posiciones" element={<PosicionesPage />} />
        <Route path="/partidos" element={<PartidosDelDiaPage />} />
        <Route path="*" element={<Navigate to="/posiciones" replace />} />
      </Routes>
    </div>
  )
}

export default App
