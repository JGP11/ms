package usecase

import (
	"context"
	"time"

	"github.com/iosif/ms-backend/internal/domain"
)

// PartidoRepository provee los partidos de una fecha y los de una liga en una temporada.
type PartidoRepository interface {
	ObtenerPartidosPorFecha(ctx context.Context, temporada int, fecha time.Time) ([]domain.Partido, error)
	ObtenerPartidosLiga(ctx context.Context, liga domain.Liga, temporada int) ([]domain.Partido, error)
}

// StatsEquipoRepository provee el log de partidos de bateo de un equipo.
type StatsEquipoRepository interface {
	ObtenerGameLogEquipo(ctx context.Context, equipoID, temporada int) ([]domain.ResultadoEquipo, error)
}

// StatsPitcherRepository provee las salidas y las temporadas de los lanzadores.
type StatsPitcherRepository interface {
	ObtenerTemporadasCarrera(ctx context.Context, pitcherID int) ([]int, error)
	ObtenerSalidasPitcher(ctx context.Context, pitcherID, temporada int) ([]domain.SalidaPitcher, error)
}

// EquipoRepository provee la información de los equipos de una liga y su
// situación en la carrera por los playoffs.
type EquipoRepository interface {
	ObtenerEquiposLiga(ctx context.Context, liga domain.Liga, temporada int) ([]domain.Equipo, error)
	ObtenerSituacionPlayoffs(ctx context.Context, liga domain.Liga, temporada int, fecha time.Time) (map[int]domain.EstadoAcceso, error)
}
