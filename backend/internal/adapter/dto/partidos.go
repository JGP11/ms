package dto

import (
	"time"

	"github.com/iosif/ms-backend/internal/domain"
	"github.com/iosif/ms-backend/internal/usecase"
)

// porAnunciar se muestra cuando la API no publica un abridor para el partido.
const porAnunciar = "Por anunciar"

// noDisponible se usa cuando una lectura no se puede calcular.
const noDisponible = "N/A"

// EquipoPartidoDTO identifica a un equipo dentro de un partido.
type EquipoPartidoDTO struct {
	Nombre      string `json:"nombre"`
	Abreviatura string `json:"abreviatura"`
	LogoURL     string `json:"logo_url"`
	Color       string `json:"color"`
}

// LineaEquipoDTO son las columnas del marcador para un equipo.
type LineaEquipoDTO struct {
	Carreras int `json:"carreras"`
	Hits     int `json:"hits"`
	Errores  int `json:"errores"`
}

// BasesDTO indica qué bases están ocupadas.
type BasesDTO struct {
	Primera bool `json:"primera"`
	Segunda bool `json:"segunda"`
	Tercera bool `json:"tercera"`
}

// EnVivoDTO es el estado de un partido en curso.
type EnVivoDTO struct {
	Bases    BasesDTO `json:"bases"`
	Balls    int      `json:"balls"`
	Strikes  int      `json:"strikes"`
	Outs     int      `json:"outs"`
	Inning   int      `json:"inning"`
	Alta     bool     `json:"alta"`
	Bateador string   `json:"bateador"`
	Lanzador string   `json:"lanzador"`
	// BateLocal indica si el equipo al bate es el local, para colorear el diamante.
	BateLocal bool `json:"bate_local"`
	// Identificadores de los pitchers vigentes. El frontend los usa para saber si
	// cambió el lanzador y, solo entonces, volver a pedir el detalle.
	PitcherLocalID     int `json:"pitcher_local_id"`
	PitcherVisitanteID int `json:"pitcher_visitante_id"`
}

// PartidoResumenDTO es la información compacta de un partido, la que se ve con
// la tarjeta cerrada.
type PartidoResumenDTO struct {
	ID             int              `json:"id"`
	Inicio         string           `json:"inicio"`
	Estado         string           `json:"estado"`
	Local          EquipoPartidoDTO `json:"local"`
	Visitante      EquipoPartidoDTO `json:"visitante"`
	LineaLocal     LineaEquipoDTO   `json:"linea_local"`
	LineaVisitante LineaEquipoDTO   `json:"linea_visitante"`
	EnVivo         *EnVivoDTO       `json:"en_vivo"`
}

// PartidosResponse es la respuesta de GET /api/partidos.
type PartidosResponse struct {
	Partidos []PartidoResumenDTO `json:"partidos"`
}

// StatsEquipoPartidoDTO son las estadísticas de un equipo en un partido.
type StatsEquipoPartidoDTO struct {
	Racha    string   `json:"racha"`
	Badges   []string `json:"badges"`
	Carreras string   `json:"carreras"`
	OPS      string   `json:"ops"`
}

// RecordPitcherDTO es el récord del lanzador en sus dos lecturas.
type RecordPitcherDTO struct {
	Temp string `json:"temp"`
	VsR  string `json:"vs_r"`
}

// ValorDobleDTO es una métrica del lanzador en sus dos lecturas.
type ValorDobleDTO struct {
	Ult3 string `json:"ult_3"`
	VsR  string `json:"vs_r"`
}

// StatsPitcherDTO son las estadísticas de un lanzador abridor.
type StatsPitcherDTO struct {
	Foto   string           `json:"foto"`
	Nombre string           `json:"nombre"`
	Record RecordPitcherDTO `json:"record"`
	ERA    ValorDobleDTO    `json:"era"`
	WHIP   ValorDobleDTO    `json:"whip"`
}

// DetallePartidoResponse es la respuesta de GET /api/partidos/{id}/detalle.
type DetallePartidoResponse struct {
	StatsLocal       StatsEquipoPartidoDTO `json:"stats_local"`
	StatsVisitante   StatsEquipoPartidoDTO `json:"stats_visitante"`
	PitcherLocal     *StatsPitcherDTO      `json:"pitcher_local"`
	PitcherVisitante *StatsPitcherDTO      `json:"pitcher_visitante"`
}

// PartidosResumenDesdeDominio convierte los partidos de la fecha en la lista compacta.
func PartidosResumenDesdeDominio(partidos []domain.Partido) PartidosResponse {
	respuesta := PartidosResponse{Partidos: make([]PartidoResumenDTO, 0, len(partidos))}
	for _, p := range partidos {
		respuesta.Partidos = append(respuesta.Partidos, PartidoResumenDTO{
			ID:        p.ID,
			Inicio:    inicioISO(p.Inicio),
			Estado:    string(p.Estado),
			Local:     equipoPartidoDesdeDominio(p.Local),
			Visitante: equipoPartidoDesdeDominio(p.Visitante),
			LineaLocal: LineaEquipoDTO{
				Carreras: p.CarrerasLocal,
				Hits:     p.HitsLocal,
				Errores:  p.ErroresLocal,
			},
			LineaVisitante: LineaEquipoDTO{
				Carreras: p.CarrerasVisitante,
				Hits:     p.HitsVisitante,
				Errores:  p.ErroresVisitante,
			},
			EnVivo: enVivoDesdeDominio(p.EnVivo),
		})
	}
	return respuesta
}

// DetallePartidoDesdeDominio convierte el detalle de un partido en la respuesta JSON.
func DetallePartidoDesdeDominio(detalle usecase.DetallePartido) DetallePartidoResponse {
	return DetallePartidoResponse{
		StatsLocal:       statsEquipoDesdeDominio(detalle.StatsLocal),
		StatsVisitante:   statsEquipoDesdeDominio(detalle.StatsVisitante),
		PitcherLocal:     statsPitcherDesdeDominio(detalle.PitcherLocal),
		PitcherVisitante: statsPitcherDesdeDominio(detalle.PitcherVisitante),
	}
}

func equipoPartidoDesdeDominio(e domain.Equipo) EquipoPartidoDTO {
	return EquipoPartidoDTO{
		Nombre:      e.Nombre,
		Abreviatura: e.Abreviatura,
		LogoURL:     e.LogoURL,
		Color:       e.Color,
	}
}

func enVivoDesdeDominio(enVivo *domain.EstadoEnVivo) *EnVivoDTO {
	if enVivo == nil {
		return nil
	}
	return &EnVivoDTO{
		Bases: BasesDTO{
			Primera: enVivo.Bases.Primera,
			Segunda: enVivo.Bases.Segunda,
			Tercera: enVivo.Bases.Tercera,
		},
		Balls:              enVivo.Balls,
		Strikes:            enVivo.Strikes,
		Outs:               enVivo.Outs,
		Inning:             enVivo.Inning,
		Alta:               enVivo.Alta,
		Bateador:           enVivo.Bateador,
		Lanzador:           enVivo.Lanzador,
		BateLocal:          enVivo.BateLocal,
		PitcherLocalID:     idDePitcher(enVivo.PitcherLocal),
		PitcherVisitanteID: idDePitcher(enVivo.PitcherVisitante),
	}
}

func idDePitcher(p *domain.Pitcher) int {
	if p == nil {
		return 0
	}
	return p.ID
}

func statsEquipoDesdeDominio(s usecase.StatsEquipoPartido) StatsEquipoPartidoDTO {
	badges := make([]string, 0, len(s.Badges))
	for _, b := range s.Badges {
		badges = append(badges, string(b))
	}
	return StatsEquipoPartidoDTO{
		Racha:    s.Racha,
		Badges:   badges,
		Carreras: s.Carreras,
		OPS:      s.OPS,
	}
}

func statsPitcherDesdeDominio(s *usecase.StatsPitcherPartido) *StatsPitcherDTO {
	if s == nil || s.Pitcher == nil {
		return &StatsPitcherDTO{
			Nombre: porAnunciar,
			Record: RecordPitcherDTO{Temp: noDisponible, VsR: noDisponible},
			ERA:    ValorDobleDTO{Ult3: noDisponible, VsR: noDisponible},
			WHIP:   ValorDobleDTO{Ult3: noDisponible, VsR: noDisponible},
		}
	}
	return &StatsPitcherDTO{
		Foto:   s.Pitcher.Foto,
		Nombre: s.Pitcher.Nombre,
		Record: RecordPitcherDTO{Temp: s.Record.Temporada, VsR: s.Record.VsRival},
		ERA:    ValorDobleDTO{Ult3: s.ERA.UltimasTres, VsR: s.ERA.VsRival},
		WHIP:   ValorDobleDTO{Ult3: s.WHIP.UltimasTres, VsR: s.WHIP.VsRival},
	}
}

func inicioISO(inicio time.Time) string {
	if inicio.IsZero() {
		return ""
	}
	return inicio.UTC().Format(time.RFC3339)
}
