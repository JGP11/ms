package domain

import "time"

// Bases indica qué bases están ocupadas.
type Bases struct {
	Primera bool
	Segunda bool
	Tercera bool
}

// EstadoEnVivo describe el estado de un partido en curso.
type EstadoEnVivo struct {
	Bases    Bases
	Balls    int
	Strikes  int
	Outs     int
	Inning   int
	Alta     bool
	Bateador string
	Lanzador string
	// BateLocal indica que el equipo que batea es el local; sirve para colorear el
	// diamante con el color del equipo al bate.
	BateLocal bool
	// Pitchers que ocupan el puesto en cada equipo en este momento. Sustituyen al
	// abridor anunciado mientras el partido está en juego.
	PitcherLocal     *Pitcher
	PitcherVisitante *Pitcher
}

// PitcherDeEquipo devuelve el lanzador vigente del equipo: si el partido está en
// vivo, el que ocupa el puesto en ese momento; en cualquier otro estado, el abridor
// anunciado. Si la API no publica el pitcher actual, se cae al abridor.
func (p Partido) PitcherDeEquipo(local bool) *Pitcher {
	if p.EnVivo != nil {
		actual := p.EnVivo.PitcherVisitante
		if local {
			actual = p.EnVivo.PitcherLocal
		}
		if actual != nil {
			return actual
		}
	}
	if local {
		return p.PitcherLocal
	}
	return p.PitcherVisitante
}

type Partido struct {
	ID                int
	Fecha             time.Time
	Inicio            time.Time
	Local             Equipo
	Visitante         Equipo
	Estado            EstadoPartido
	CarrerasLocal     int
	CarrerasVisitante int
	HitsLocal         int
	HitsVisitante     int
	ErroresLocal      int
	ErroresVisitante  int
	PitcherLocal      *Pitcher
	PitcherVisitante  *Pitcher
	EnVivo            *EstadoEnVivo
}

// EsLocal determina si el equipo jugó como local en este partido.
func (p Partido) EsLocal(equipoID int) bool {
	return p.Local.ID == equipoID
}

// Ganado determina si el equipo ganó este partido.
// Solo aplica para partidos en estado Final.
func (p Partido) Ganado(equipoID int) bool {
	if p.Estado != EstadoFinal {
		return false
	}
	if p.EsLocal(equipoID) {
		return p.CarrerasLocal > p.CarrerasVisitante
	}
	return p.CarrerasVisitante > p.CarrerasLocal
}

// CarrerasEquipo devuelve las carreras anotadas por el equipo en este partido.
func (p Partido) CarrerasEquipo(equipoID int) int {
	if p.EsLocal(equipoID) {
		return p.CarrerasLocal
	}
	return p.CarrerasVisitante
}

// ResultadoEquipo representa el resultado de bateo de un equipo en un partido.
type ResultadoEquipo struct {
	EquipoID int
	Fecha    time.Time
	Ganado   bool
	Carreras int
	Hits     int
	BB       int
	HBP      int
	AB       int
	TB       int
	SF       int
	EsLocal  bool
}
