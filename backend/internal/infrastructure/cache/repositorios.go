package cache

import (
	"context"
	"fmt"
	"time"

	"github.com/iosif/ms-backend/internal/domain"
	"github.com/iosif/ms-backend/internal/usecase"
)

// Tiempos de vida por tipo de dato. Los equipos, las temporadas y las carreras
// cambian muy poco; los partidos del día pueden cambiar en cualquier momento.
const (
	formatoFecha = "2006-01-02"

	ttlEquipos        = 24 * time.Hour
	ttlPartidosHoy    = 30 * time.Second
	ttlPartidosPasado = 10 * time.Minute
	ttlPartidosLiga   = 15 * time.Minute
	ttlGameLogEquipo  = 30 * time.Minute
	ttlSalidas        = 30 * time.Minute
	ttlTemporadas     = 24 * time.Hour
	ttlPlayoffs       = 30 * time.Minute

	// ttlTemporadaCerrada es el tiempo de vida de los datos de una temporada ya
	// terminada: nada de lo que contienen puede volver a cambiar.
	ttlTemporadaCerrada = 24 * time.Hour
)

// esTemporadaCerrada indica si la temporada ya terminó.
func esTemporadaCerrada(temporada int) bool {
	return temporada < time.Now().Year()
}

// Fuente provee los datos originales; es el cliente de la MLB Stats API.
type Fuente interface {
	usecase.EquipoRepository
	usecase.PartidoRepository
	usecase.StatsEquipoRepository
	usecase.StatsPitcherRepository
}

// Repositorios implementa los puertos de los casos de uso añadiendo caché
// sobre una Fuente. Es un decorador: el dominio y los casos de uso no cambian.
type Repositorios struct {
	origen Fuente
	cache  *Cache
}

var (
	_ usecase.EquipoRepository       = (*Repositorios)(nil)
	_ usecase.PartidoRepository      = (*Repositorios)(nil)
	_ usecase.StatsEquipoRepository  = (*Repositorios)(nil)
	_ usecase.StatsPitcherRepository = (*Repositorios)(nil)
)

// Envolver construye el decorador de caché sobre una fuente de datos.
func Envolver(origen Fuente) *Repositorios {
	return &Repositorios{origen: origen, cache: Nueva()}
}

// ObtenerEquiposLiga devuelve los equipos de una liga, con caché larga.
func (r *Repositorios) ObtenerEquiposLiga(ctx context.Context, liga domain.Liga, temporada int) ([]domain.Equipo, error) {
	clave := fmt.Sprintf("equipos:%s:%d", liga, temporada)
	return recordar(r.cache, clave, ttlEquipos, func() ([]domain.Equipo, error) {
		return r.origen.ObtenerEquiposLiga(ctx, liga, temporada)
	})
}

// ObtenerSituacionPlayoffs devuelve la situación de cada equipo en la carrera por
// los playoffs a la fecha indicada.
func (r *Repositorios) ObtenerSituacionPlayoffs(
	ctx context.Context,
	liga domain.Liga,
	temporada int,
	fecha time.Time,
) (map[int]domain.EstadoAcceso, error) {
	clave := fmt.Sprintf("playoffs:%s:%d:%s", liga, temporada, fecha.Format(formatoFecha))
	return recordar(r.cache, clave, ttlPlayoffs, func() (map[int]domain.EstadoAcceso, error) {
		return r.origen.ObtenerSituacionPlayoffs(ctx, liga, temporada, fecha)
	})
}

// ObtenerPartidosPorFecha devuelve los partidos de una fecha. El tiempo de vida
// depende de la fecha: corto para hoy, largo para las fechas ya cerradas.
func (r *Repositorios) ObtenerPartidosPorFecha(ctx context.Context, temporada int, fecha time.Time) ([]domain.Partido, error) {
	clave := fmt.Sprintf("partidos-dia:%d:%s", temporada, fecha.Format(formatoFecha))
	return recordar(r.cache, clave, ttlDeFecha(fecha), func() ([]domain.Partido, error) {
		return r.origen.ObtenerPartidosPorFecha(ctx, temporada, fecha)
	})
}

// ttlDeFecha acorta el tiempo de vida cuando la fecha es hoy, porque los partidos
// pueden estar en juego; en fechas pasadas el resultado ya no cambia.
func ttlDeFecha(fecha time.Time) time.Duration {
	if fecha.Format(formatoFecha) == time.Now().Format(formatoFecha) {
		return ttlPartidosHoy
	}
	return ttlPartidosPasado
}

// ObtenerPartidosLiga devuelve los partidos de toda la liga en una temporada. Los
// partidos del día cambian, así que la temporada en curso se refresca a menudo; una
// temporada ya terminada se guarda un día entero.
func (r *Repositorios) ObtenerPartidosLiga(ctx context.Context, liga domain.Liga, temporada int) ([]domain.Partido, error) {
	clave := fmt.Sprintf("partidos-liga:%s:%d", liga, temporada)
	ttl := ttlPartidosLiga
	if esTemporadaCerrada(temporada) {
		ttl = ttlTemporadaCerrada
	}
	return recordar(r.cache, clave, ttl, func() ([]domain.Partido, error) {
		return r.origen.ObtenerPartidosLiga(ctx, liga, temporada)
	})
}

// ObtenerGameLogEquipo devuelve el log de bateo de un equipo.
func (r *Repositorios) ObtenerGameLogEquipo(ctx context.Context, equipoID, temporada int) ([]domain.ResultadoEquipo, error) {
	clave := fmt.Sprintf("gamelog-equipo:%d:%d", equipoID, temporada)
	ttl := ttlGameLogEquipo
	if esTemporadaCerrada(temporada) {
		ttl = ttlTemporadaCerrada
	}
	return recordar(r.cache, clave, ttl, func() ([]domain.ResultadoEquipo, error) {
		return r.origen.ObtenerGameLogEquipo(ctx, equipoID, temporada)
	})
}

// ObtenerTemporadasCarrera devuelve las temporadas de un lanzador, con caché larga.
func (r *Repositorios) ObtenerTemporadasCarrera(ctx context.Context, pitcherID int) ([]int, error) {
	clave := fmt.Sprintf("temporadas:%d", pitcherID)
	return recordar(r.cache, clave, ttlTemporadas, func() ([]int, error) {
		return r.origen.ObtenerTemporadasCarrera(ctx, pitcherID)
	})
}

// ObtenerSalidasPitcher devuelve las salidas de un lanzador en una temporada. Al cachear
// por temporada, el agregado de carrera contra el rival reutiliza estas salidas entre fechas.
// Una temporada cerrada se guarda un día entero: el agregado de carrera de un lanzador
// veterano consulta una temporada por año de su carrera y ninguna de las pasadas cambia.
func (r *Repositorios) ObtenerSalidasPitcher(ctx context.Context, pitcherID, temporada int) ([]domain.SalidaPitcher, error) {
	clave := fmt.Sprintf("salidas:%d:%d", pitcherID, temporada)
	ttl := ttlSalidas
	if esTemporadaCerrada(temporada) {
		ttl = ttlTemporadaCerrada
	}
	return recordar(r.cache, clave, ttl, func() ([]domain.SalidaPitcher, error) {
		return r.origen.ObtenerSalidasPitcher(ctx, pitcherID, temporada)
	})
}
