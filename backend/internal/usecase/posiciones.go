package usecase

import (
	"context"
	"sort"
	"time"

	"github.com/iosif/ms-backend/internal/domain"
)

// EquipoPosicion es la fila de una tabla de posiciones.
type EquipoPosicion struct {
	Equipo   domain.Equipo
	Ganados  int
	Perdidos int
	PCT      string
	PA       string
	Racha    string
	Casa     string
	Vis      string
	Acceso   domain.EstadoAcceso
}

// TablaDivision agrupa las filas de una división.
type TablaDivision struct {
	Division domain.Division
	Equipos  []EquipoPosicion
}

// Posiciones es el resultado completo del caso de uso.
type Posiciones struct {
	TablaGeneral []EquipoPosicion
	Divisiones   []TablaDivision
}

// ObtenerPosiciones calcula las posiciones de una liga hasta una fecha,
// recalculando todas las columnas según la ventana temporal activa.
type ObtenerPosiciones struct {
	equipos  EquipoRepository
	partidos PartidoRepository
}

// NuevoObtenerPosiciones construye el caso de uso con sus dependencias.
func NuevoObtenerPosiciones(equipos EquipoRepository, partidos PartidoRepository) *ObtenerPosiciones {
	return &ObtenerPosiciones{equipos: equipos, partidos: partidos}
}

// Ejecutar obtiene y calcula la tabla general y las tablas de división.
func (uc *ObtenerPosiciones) Ejecutar(
	ctx context.Context,
	liga domain.Liga,
	temporada int,
	fecha time.Time,
	ventana domain.VentanaTemporal,
) (Posiciones, error) {
	equipos, err := uc.equipos.ObtenerEquiposLiga(ctx, liga, temporada)
	if err != nil {
		return Posiciones{}, err
	}

	partidosPorEquipo, err := uc.partidosDeCadaEquipo(ctx, equipos, liga, temporada, fecha)
	if err != nil {
		return Posiciones{}, err
	}

	filas := make([]EquipoPosicion, 0, len(equipos))
	for i, equipo := range equipos {
		enVentana := domain.FiltrarPorVentanaTemporal(partidosPorEquipo[i], ventana, fecha)
		filas = append(filas, calcularFila(equipo, enVentana))
	}

	uc.calcularPartidosAtras(filas)
	ordenarPorRecord(filas)

	if ventana == domain.VentanaTemporada {
		if err := uc.asignarAcceso(ctx, filas, liga, temporada, fecha); err != nil {
			return Posiciones{}, err
		}
	}

	return Posiciones{
		TablaGeneral: filas,
		Divisiones:   uc.agruparPorDivision(filas),
	}, nil
}

// asignarAcceso marca la situación de cada equipo en la carrera por los playoffs.
// Solo se consulta con la temporada completa: la clasificación es un hecho de
// temporada, no de una ventana de días.
func (uc *ObtenerPosiciones) asignarAcceso(
	ctx context.Context,
	filas []EquipoPosicion,
	liga domain.Liga,
	temporada int,
	fecha time.Time,
) error {
	// La clasificación oficial devuelve la tabla al terminar el día que se le pide, así
	// que se consulta el día anterior: nuestras estadísticas son anteriores a la fecha.
	diaAnterior := fecha.AddDate(0, 0, -1)
	situaciones, err := uc.equipos.ObtenerSituacionPlayoffs(ctx, liga, temporada, diaAnterior)
	if err != nil {
		return err
	}
	for i := range filas {
		filas[i].Acceso = situaciones[filas[i].Equipo.ID]
	}
	return nil
}

// partidosDeCadaEquipo reparte los partidos de la liga por equipo. Una sola consulta
// a la liga sustituye a las quince que exigía preguntar equipo por equipo.
func (uc *ObtenerPosiciones) partidosDeCadaEquipo(
	ctx context.Context,
	equipos []domain.Equipo,
	liga domain.Liga,
	temporada int,
	fecha time.Time,
) ([][]domain.Partido, error) {
	partidos, err := uc.partidos.ObtenerPartidosLiga(ctx, liga, temporada)
	if err != nil {
		return nil, err
	}

	porEquipo := make(map[int][]domain.Partido, len(equipos))
	for _, partido := range partidos {
		// Backtesting: la liga viene entera, así que se descarta lo posterior a la fecha.
		if partido.Fecha.After(fecha) {
			continue
		}
		porEquipo[partido.Local.ID] = append(porEquipo[partido.Local.ID], partido)
		porEquipo[partido.Visitante.ID] = append(porEquipo[partido.Visitante.ID], partido)
	}

	resultados := make([][]domain.Partido, len(equipos))
	for i, equipo := range equipos {
		// Se ordenan cronológicamente: la racha depende del orden.
		ordenarCronologico(porEquipo[equipo.ID])
		resultados[i] = porEquipo[equipo.ID]
	}
	return resultados, nil
}

func calcularFila(equipo domain.Equipo, partidos []domain.Partido) EquipoPosicion {
	ganados, perdidos := domain.CalcularGanadosPerdidos(partidos, equipo.ID)
	casa, visitante := domain.CalcularCasaVis(partidos, equipo.ID)
	racha := domain.CalcularRacha(domain.ExtraerResultadosRacha(partidos, equipo.ID))
	return EquipoPosicion{
		Equipo:   equipo,
		Ganados:  ganados,
		Perdidos: perdidos,
		PCT:      domain.CalcularPCT(ganados, perdidos),
		Racha:    racha,
		Casa:     casa,
		Vis:      visitante,
	}
}

// calcularPartidosAtras asigna PA respecto al líder de cada división.
func (uc *ObtenerPosiciones) calcularPartidosAtras(filas []EquipoPosicion) {
	for _, indices := range indicesPorDivision(filas) {
		lider := mejorPCT(filas, indices)
		for _, i := range indices {
			filas[i].PA = domain.CalcularPA(
				filas[i].Ganados, filas[i].Perdidos,
				filas[lider].Ganados, filas[lider].Perdidos,
			)
		}
	}
}

func (uc *ObtenerPosiciones) agruparPorDivision(filas []EquipoPosicion) []TablaDivision {
	ordenadas := []domain.Division{domain.DivisionEste, domain.DivisionCentral, domain.DivisionOeste}
	var tablas []TablaDivision
	for _, division := range ordenadas {
		var equipos []EquipoPosicion
		for _, fila := range filas {
			if fila.Equipo.Division == division {
				equipos = append(equipos, fila)
			}
		}
		tablas = append(tablas, TablaDivision{Division: division, Equipos: equipos})
	}
	return tablas
}

func indicesPorDivision(filas []EquipoPosicion) map[domain.Division][]int {
	indices := map[domain.Division][]int{}
	for i, fila := range filas {
		indices[fila.Equipo.Division] = append(indices[fila.Equipo.Division], i)
	}
	return indices
}

// mejorPCT devuelve el índice del equipo con mejor porcentaje de ganados.
func mejorPCT(filas []EquipoPosicion, indices []int) int {
	mejor := indices[0]
	for _, i := range indices[1:] {
		if tieneMejorPCT(filas[i], filas[mejor]) {
			mejor = i
		}
	}
	return mejor
}

// tieneMejorPCT compara sin flotantes: a/(a+b) > c/(c+d)  a·(c+d) > c·(a+b).
func tieneMejorPCT(a, b EquipoPosicion) bool {
	juegosA := a.Ganados + a.Perdidos
	juegosB := b.Ganados + b.Perdidos
	if juegosA == 0 {
		return false
	}
	if juegosB == 0 {
		return true
	}
	return a.Ganados*juegosB > b.Ganados*juegosA
}

func ordenarPorRecord(filas []EquipoPosicion) {
	sort.SliceStable(filas, func(i, j int) bool {
		if filas[i].Ganados != filas[j].Ganados {
			return filas[i].Ganados > filas[j].Ganados
		}
		if filas[i].Perdidos != filas[j].Perdidos {
			return filas[i].Perdidos < filas[j].Perdidos
		}
		return tieneMejorPCT(filas[i], filas[j])
	})
}

func ordenarCronologico(partidos []domain.Partido) {
	sort.SliceStable(partidos, func(i, j int) bool {
		return partidos[i].Fecha.Before(partidos[j].Fecha)
	})
}
