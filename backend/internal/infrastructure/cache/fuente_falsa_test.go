package cache

import (
	"context"
	"sync"
	"time"

	"github.com/iosif/ms-backend/internal/domain"
)

// fuenteFalsa cuenta cuántas veces se llama a cada método.
type fuenteFalsa struct {
	mu                   sync.Mutex
	llamadasEquipos      int
	llamadasPartidos     int
	llamadasPartidosLiga int
	llamadasSalidas      int
	llamadasTemporadas   int
	llamadasPlayoffs     int
	llamadasGameLog      int
}

func (f *fuenteFalsa) ObtenerEquiposLiga(ctx context.Context, liga domain.Liga, temporada int) ([]domain.Equipo, error) {
	f.mu.Lock()
	f.llamadasEquipos++
	f.mu.Unlock()
	return []domain.Equipo{{ID: 141, Nombre: "Blue Jays"}}, nil
}

func (f *fuenteFalsa) ObtenerPartidosPorFecha(ctx context.Context, temporada int, fecha time.Time) ([]domain.Partido, error) {
	f.mu.Lock()
	f.llamadasPartidos++
	f.mu.Unlock()
	return []domain.Partido{{ID: 1}}, nil
}

func (f *fuenteFalsa) ObtenerPartidosLiga(ctx context.Context, liga domain.Liga, temporada int) ([]domain.Partido, error) {
	f.mu.Lock()
	f.llamadasPartidosLiga++
	f.mu.Unlock()
	return []domain.Partido{{ID: 2}}, nil
}

func (f *fuenteFalsa) ObtenerGameLogEquipo(ctx context.Context, equipoID, temporada int) ([]domain.ResultadoEquipo, error) {
	f.mu.Lock()
	f.llamadasGameLog++
	f.mu.Unlock()
	return []domain.ResultadoEquipo{{EquipoID: equipoID, Ganado: true}}, nil
}

func (f *fuenteFalsa) ObtenerSalidasPitcher(ctx context.Context, pitcherID, temporada int) ([]domain.SalidaPitcher, error) {
	f.mu.Lock()
	f.llamadasSalidas++
	f.mu.Unlock()
	return []domain.SalidaPitcher{{PitcherID: pitcherID, IP: 6}}, nil
}

func (f *fuenteFalsa) ObtenerTemporadasCarrera(ctx context.Context, pitcherID int) ([]int, error) {
	f.mu.Lock()
	f.llamadasTemporadas++
	f.mu.Unlock()
	return []int{2024, 2025, 2026}, nil
}

func (f *fuenteFalsa) ObtenerSituacionPlayoffs(
	ctx context.Context,
	liga domain.Liga,
	temporada int,
	fecha time.Time,
) (map[int]domain.EstadoAcceso, error) {
	f.mu.Lock()
	f.llamadasPlayoffs++
	f.mu.Unlock()
	return map[int]domain.EstadoAcceso{141: domain.AccesoCampeonDivision}, nil
}
