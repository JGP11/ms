package usecase

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/iosif/ms-backend/internal/domain"
)

// ErrPartidoNoEncontrado indica que el partido solicitado no existe en la fecha.
var ErrPartidoNoEncontrado = errors.New("partido no encontrado")

// concurrenciaTemporadas limita cuántas temporadas de la carrera de un lanzador
// se consultan a la vez.
const concurrenciaTemporadas = 4

// StatsEquipoPartido agrupa las estadísticas de un equipo en un partido.
type StatsEquipoPartido struct {
	Racha    string
	Badges   []domain.TipoRacha
	Carreras string
	OPS      string
}

// RecordPitcher es el récord de un lanzador en sus dos lecturas.
type RecordPitcher struct {
	Temporada string
	VsRival   string
}

// ValorDoble es una métrica de un lanzador en sus dos lecturas.
type ValorDoble struct {
	UltimasTres string
	VsRival     string
}

// StatsPitcherPartido agrupa las estadísticas de un lanzador abridor.
type StatsPitcherPartido struct {
	Pitcher *domain.Pitcher
	Record  RecordPitcher
	ERA     ValorDoble
	WHIP    ValorDoble
}

// DetallePartido son las estadísticas de un partido concreto.
type DetallePartido struct {
	StatsLocal       StatsEquipoPartido
	StatsVisitante   StatsEquipoPartido
	PitcherLocal     *StatsPitcherPartido
	PitcherVisitante *StatsPitcherPartido
}

// ObtenerPartidosDelDia entrega los partidos de una fecha y, a demanda, el
// detalle estadístico de cada uno.
type ObtenerPartidosDelDia struct {
	partidos     PartidoRepository
	statsEquipo  StatsEquipoRepository
	statsPitcher StatsPitcherRepository
}

// NuevoObtenerPartidosDelDia construye el caso de uso con sus dependencias.
func NuevoObtenerPartidosDelDia(
	partidos PartidoRepository,
	statsEquipo StatsEquipoRepository,
	statsPitcher StatsPitcherRepository,
) *ObtenerPartidosDelDia {
	return &ObtenerPartidosDelDia{
		partidos:     partidos,
		statsEquipo:  statsEquipo,
		statsPitcher: statsPitcher,
	}
}

// Ejecutar devuelve los partidos de la fecha, sin estadísticas. Es una sola
// consulta, así que responde rápido.
func (uc *ObtenerPartidosDelDia) Ejecutar(
	ctx context.Context,
	temporada int,
	fecha time.Time,
) ([]domain.Partido, error) {
	partidos, err := uc.partidos.ObtenerPartidosPorFecha(ctx, temporada, fecha)
	if err != nil {
		return nil, err
	}
	return domain.FiltrarPorBacktesting(partidos, fecha), nil
}

// Detalle calcula las estadísticas de un partido de la fecha. Es la parte
// costosa, por eso se pide solo cuando el usuario abre una tarjeta.
func (uc *ObtenerPartidosDelDia) Detalle(
	ctx context.Context,
	temporada int,
	fecha time.Time,
	partidoID int,
) (DetallePartido, error) {
	partidos, err := uc.Ejecutar(ctx, temporada, fecha)
	if err != nil {
		return DetallePartido{}, err
	}

	// La tarjeta describe el enfrentamiento, así que sus estadísticas se calculan hasta
	// el día anterior: lo que cada equipo y cada lanzador traían al juego. Si se
	// incluyera el propio partido, la misma tarjeta cambiaría al terminar el juego.
	fechaPrevia := fecha.AddDate(0, 0, -1)
	for _, partido := range partidos {
		if partido.ID == partidoID {
			return uc.calcularDetalle(ctx, partido, temporada, fechaPrevia)
		}
	}
	return DetallePartido{}, ErrPartidoNoEncontrado
}

func (uc *ObtenerPartidosDelDia) calcularDetalle(
	ctx context.Context,
	partido domain.Partido,
	temporada int,
	fecha time.Time,
) (DetallePartido, error) {
	statsLocal, err := uc.calcularStatsEquipo(ctx, partido.Local.ID, temporada, fecha)
	if err != nil {
		return DetallePartido{}, err
	}
	statsVisitante, err := uc.calcularStatsEquipo(ctx, partido.Visitante.ID, temporada, fecha)
	if err != nil {
		return DetallePartido{}, err
	}

	pitcherLocal, err := uc.calcularStatsPitcher(ctx, partido.PitcherDeEquipo(true), partido.Visitante.ID, temporada, fecha)
	if err != nil {
		return DetallePartido{}, err
	}
	pitcherVisitante, err := uc.calcularStatsPitcher(ctx, partido.PitcherDeEquipo(false), partido.Local.ID, temporada, fecha)
	if err != nil {
		return DetallePartido{}, err
	}

	return DetallePartido{
		StatsLocal:       statsLocal,
		StatsVisitante:   statsVisitante,
		PitcherLocal:     pitcherLocal,
		PitcherVisitante: pitcherVisitante,
	}, nil
}

func (uc *ObtenerPartidosDelDia) calcularStatsEquipo(
	ctx context.Context,
	equipoID, temporada int,
	fecha time.Time,
) (StatsEquipoPartido, error) {
	resultados, err := uc.statsEquipo.ObtenerGameLogEquipo(ctx, equipoID, temporada)
	if err != nil {
		return StatsEquipoPartido{}, err
	}

	validos := domain.FiltrarResultadosPorBacktesting(resultados, fecha)
	domain.OrdenarResultadosPorFecha(validos)

	secuencia := domain.SecuenciaRacha(validos)
	ultimosTres := domain.UltimosResultados(validos, 3)
	hits, bb, hbp, ab, tb, sf, _ := domain.AcumularResultados(ultimosTres)

	return StatsEquipoPartido{
		Racha:    domain.CalcularRacha(secuencia),
		Badges:   domain.ObtenerBadges(secuencia, 5),
		Carreras: domain.CalcularPromedioCarreras(domain.ExtraerCarrerasDeResultados(ultimosTres)),
		OPS:      domain.CalcularOPS(hits, bb, hbp, ab, sf, tb),
	}, nil
}

func (uc *ObtenerPartidosDelDia) calcularStatsPitcher(
	ctx context.Context,
	pitcher *domain.Pitcher,
	rivalID, temporada int,
	fecha time.Time,
) (*StatsPitcherPartido, error) {
	if pitcher == nil {
		return nil, nil
	}

	salidas, err := uc.statsPitcher.ObtenerSalidasPitcher(ctx, pitcher.ID, temporada)
	if err != nil {
		return nil, err
	}
	deTemporada := domain.FiltrarSalidasPorBacktesting(salidas, fecha)
	domain.OrdenarSalidasPorFecha(deTemporada)

	recordTemporada := domain.AcumularSalidas(deTemporada)
	ultimasTres := domain.AcumularSalidas(domain.UltimasSalidas(deTemporada, 3))

	vsRivalSalidas, err := uc.salidasContraRival(ctx, pitcher.ID, rivalID, temporada)
	if err != nil {
		return nil, err
	}
	vsRival := domain.FiltrarSalidasPorBacktesting(vsRivalSalidas, fecha)
	agregadoVsRival := domain.AcumularSalidas(vsRival)

	recordVsRival, eraVsRival, whipVsRival := "N/A", "N/A", "N/A"
	if len(vsRival) > 0 {
		recordVsRival = domain.FormatearRecord(agregadoVsRival.Ganados, agregadoVsRival.Perdidos)
		eraVsRival = domain.CalcularERA(agregadoVsRival.ER, agregadoVsRival.IP)
		whipVsRival = domain.CalcularWHIP(agregadoVsRival.BB, agregadoVsRival.H, agregadoVsRival.IP)
	}

	return &StatsPitcherPartido{
		Pitcher: pitcher,
		Record: RecordPitcher{
			Temporada: domain.FormatearRecord(recordTemporada.Ganados, recordTemporada.Perdidos),
			VsRival:   recordVsRival,
		},
		ERA: ValorDoble{
			UltimasTres: domain.CalcularERA(ultimasTres.ER, ultimasTres.IP),
			VsRival:     eraVsRival,
		},
		WHIP: ValorDoble{
			UltimasTres: domain.CalcularWHIP(ultimasTres.BB, ultimasTres.H, ultimasTres.IP),
			VsRival:     whipVsRival,
		},
	}, nil
}

// salidasContraRival agrega las salidas de toda la carrera del lanzador contra un
// rival. La MLB Stats API no devuelve IP ni ER para el endpoint vsTeam, por lo que
// el agregado se construye temporada a temporada desde el gameLog de pitcheo.
func (uc *ObtenerPartidosDelDia) salidasContraRival(
	ctx context.Context,
	pitcherID, rivalID, temporada int,
) ([]domain.SalidaPitcher, error) {
	temporadas, err := uc.statsPitcher.ObtenerTemporadasCarrera(ctx, pitcherID)
	if err != nil {
		return nil, err
	}

	var aConsultar []int
	for _, t := range temporadas {
		if t <= temporada {
			aConsultar = append(aConsultar, t)
		}
	}

	porTemporada := make([][]domain.SalidaPitcher, len(aConsultar))
	errores := make([]error, len(aConsultar))

	semaforo := make(chan struct{}, concurrenciaTemporadas)
	var wg sync.WaitGroup
	for i, t := range aConsultar {
		wg.Add(1)
		go func(indice, anio int) {
			defer wg.Done()
			semaforo <- struct{}{}
			defer func() { <-semaforo }()
			porTemporada[indice], errores[indice] = uc.statsPitcher.ObtenerSalidasPitcher(ctx, pitcherID, anio)
		}(i, t)
	}
	wg.Wait()

	for _, e := range errores {
		if e != nil {
			return nil, e
		}
	}

	var contraRival []domain.SalidaPitcher
	for _, delTemporada := range porTemporada {
		for _, salida := range delTemporada {
			if salida.RivalID == rivalID {
				contraRival = append(contraRival, salida)
			}
		}
	}
	return contraRival, nil
}
