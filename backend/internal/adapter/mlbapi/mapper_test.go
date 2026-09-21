package mlbapi

import (
	"testing"
	"time"

	"github.com/iosif/ms-backend/internal/domain"
)

func TestMapEquiposFiltraPorLiga(t *testing.T) {
	json := []byte(`{"teams":[
		{"id":141,"name":"Toronto Blue Jays","abbreviation":"TOR","league":{"id":103},"division":{"id":201}},
		{"id":144,"name":"Atlanta Braves","abbreviation":"ATL","league":{"id":104},"division":{"id":204}}
	]}`)

	t.Run("M1/M2/M3: AL devuelve solo equipos de la Liga Americana", func(t *testing.T) {
		equipos, err := MapEquipos(json, domain.LigaAL)
		if err != nil {
			t.Fatalf("error inesperado: %v", err)
		}
		if len(equipos) != 1 {
			t.Fatalf("esperaba 1 equipo de AL, got %d", len(equipos))
		}
		e := equipos[0]
		if e.ID != 141 || e.Nombre != "Toronto Blue Jays" || e.Abreviatura != "TOR" {
			t.Errorf("equipo inesperado: %+v", e)
		}
		if e.Liga != domain.LigaAL {
			t.Errorf("liga = %q, want AL", e.Liga)
		}
		if e.Division != domain.DivisionEste {
			t.Errorf("division = %q, want Este", e.Division)
		}
	})

	t.Run("M4/M5: NL filtra y excluye equipos de AL", func(t *testing.T) {
		equipos, err := MapEquipos(json, domain.LigaNL)
		if err != nil {
			t.Fatalf("error inesperado: %v", err)
		}
		if len(equipos) != 1 || equipos[0].ID != 144 {
			t.Fatalf("esperaba solo Atlanta (144), got %+v", equipos)
		}
		for _, e := range equipos {
			if e.Liga != domain.LigaNL {
				t.Errorf("equipo de AL apareció en NL: %+v", e)
			}
		}
	})
}

func TestMapEquiposColorYLogo(t *testing.T) {
	json := []byte(`{"teams":[{"id":147,"name":"New York Yankees","abbreviation":"NYY","league":{"id":103},"division":{"id":201}}]}`)
	equipos, err := MapEquipos(json, domain.LigaAL)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if equipos[0].Color == "" {
		t.Error("el color del equipo no debería estar vacío")
	}
	if equipos[0].LogoURL == "" {
		t.Error("la URL del logo no debería estar vacía")
	}
}

func TestMapEquiposJSONInvalido(t *testing.T) {
	if _, err := MapEquipos([]byte("{no json"), domain.LigaAL); err == nil {
		t.Error("esperaba error con JSON inválido")
	}
}

func TestMapPartidosCamposBasicos(t *testing.T) {
	json := []byte(`{"dates":[{"games":[{
		"gamePk":777245,
		"gameDate":"2025-07-04T23:10:00Z",
		"officialDate":"2025-07-04",
		"status":{"abstractGameState":"Final","detailedState":"Final"},
		"teams":{
			"away":{"team":{"id":111,"name":"Boston Red Sox"},"score":11,
				"probablePitcher":{"id":608337,"fullName":"Lucas Giolito"}},
			"home":{"team":{"id":120,"name":"Washington Nationals"},"score":2}
		}
	}]}]}`)

	partidos, err := MapPartidos(json)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if len(partidos) != 1 {
		t.Fatalf("esperaba 1 partido, got %d", len(partidos))
	}
	p := partidos[0]
	if p.ID != 777245 {
		t.Errorf("ID = %d, want 777245", p.ID)
	}
	if p.Fecha.Format(formatoFecha) != "2025-07-04" {
		t.Errorf("fecha = %s, want 2025-07-04", p.Fecha.Format(formatoFecha))
	}
	if p.Inicio.IsZero() {
		t.Error("la hora de inicio debería extraerse del gameDate")
	}
	if p.Local.ID != 120 || p.Visitante.ID != 111 {
		t.Errorf("local/visitante = %d/%d, want 120/111", p.Local.ID, p.Visitante.ID)
	}
	if p.Estado != domain.EstadoFinal {
		t.Errorf("estado = %q, want Final", p.Estado)
	}
	if p.CarrerasLocal != 2 || p.CarrerasVisitante != 11 {
		t.Errorf("marcador = %d-%d, want 2-11", p.CarrerasLocal, p.CarrerasVisitante)
	}
	if p.PitcherVisitante == nil || p.PitcherVisitante.Nombre != "Lucas Giolito" {
		t.Errorf("pitcher visitante inesperado: %+v", p.PitcherVisitante)
	}
	if p.PitcherLocal != nil {
		t.Errorf("pitcher local debería ser nil, got %+v", p.PitcherLocal)
	}
}

func TestMapPartidosEstados(t *testing.T) {
	casos := []struct {
		abstract, detailed string
		want               domain.EstadoPartido
	}{
		{"Final", "Final", domain.EstadoFinal},
		{"Live", "In Progress", domain.EstadoEnProgreso},
		{"Preview", "Scheduled", domain.EstadoProgramado},
		{"Preview", "Postponed", domain.EstadoPospuesto},
		{"Live", "Suspended", domain.EstadoSuspendido},
	}
	for _, c := range casos {
		json := []byte(`{"dates":[{"games":[{
			"gamePk":1,"officialDate":"2025-07-04",
			"status":{"abstractGameState":"` + c.abstract + `","detailedState":"` + c.detailed + `"},
			"teams":{"away":{"team":{"id":1,"name":"A"}},"home":{"team":{"id":2,"name":"B"}}}
		}]}]}`)
		partidos, err := MapPartidos(json)
		if err != nil {
			t.Fatalf("error inesperado: %v", err)
		}
		if partidos[0].Estado != c.want {
			t.Errorf("(%s,%s) estado = %q, want %q", c.abstract, c.detailed, partidos[0].Estado, c.want)
		}
	}
}

// La MLB lista a veces el mismo partido dos veces —la fecha original pospuesta y la de
// reposición— bajo el mismo identificador; debe quedar solo la versión que se jugó.
func TestSinPartidosRepetidos(t *testing.T) {
	partidos := []domain.Partido{
		{ID: 1, Fecha: time.Date(2025, 6, 16, 0, 0, 0, 0, time.UTC), Estado: domain.EstadoPospuesto},
		{ID: 1, Fecha: time.Date(2025, 6, 17, 0, 0, 0, 0, time.UTC), Estado: domain.EstadoFinal},
		{ID: 2, Fecha: time.Date(2025, 6, 18, 0, 0, 0, 0, time.UTC), Estado: domain.EstadoFinal},
		{ID: 2, Fecha: time.Date(2025, 6, 18, 0, 0, 0, 0, time.UTC), Estado: domain.EstadoFinal},
		{ID: 3, Fecha: time.Date(2025, 6, 19, 0, 0, 0, 0, time.UTC), Estado: domain.EstadoProgramado},
	}

	unicos := sinPartidosRepetidos(partidos)
	if len(unicos) != 3 {
		t.Fatalf("esperaba 3 partidos, got %d", len(unicos))
	}
	if unicos[0].Estado != domain.EstadoFinal {
		t.Errorf("estado = %q, want Final (se conserva la versión jugada)", unicos[0].Estado)
	}
	if unicos[0].Fecha.Format(formatoFecha) != "2025-06-17" {
		t.Errorf("fecha = %s, want 2025-06-17", unicos[0].Fecha.Format(formatoFecha))
	}
	if unicos[1].ID != 2 || unicos[2].ID != 3 {
		t.Errorf("identificadores = %d, %d, want 2, 3", unicos[1].ID, unicos[2].ID)
	}
}

func TestMapGameLogEquipo(t *testing.T) {
	json := []byte(`{"stats":[{"splits":[
		{"date":"2025-07-04","isHome":true,"isWin":true,"stat":{
			"runs":5,"hits":10,"baseOnBalls":3,"hitByPitch":1,"atBats":35,"totalBases":15,"sacFlies":1}},
		{"date":"2025-07-04","isHome":true,"isWin":false,"stat":{
			"runs":2,"hits":6,"baseOnBalls":2,"hitByPitch":0,"atBats":30,"totalBases":8,"sacFlies":0}}
	]}]}`)

	resultados, err := MapGameLogEquipo(json, 141)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if len(resultados) != 2 {
		t.Fatalf("esperaba 2 registros, got %d", len(resultados))
	}
	r := resultados[0]
	if r.EquipoID != 141 {
		t.Errorf("EquipoID = %d, want 141", r.EquipoID)
	}
	if !r.EsLocal {
		t.Error("EsLocal debería ser true")
	}
	if !r.Ganado {
		t.Error("Ganado debería ser true")
	}
	if r.Hits != 10 || r.BB != 3 || r.HBP != 1 || r.AB != 35 || r.TB != 15 || r.SF != 1 || r.Carreras != 5 {
		t.Errorf("estadísticas inesperadas: %+v", r)
	}
	// M14: doble carta genera dos registros separados con la misma fecha
	if !resultados[0].Fecha.Equal(resultados[1].Fecha) {
		t.Error("ambos registros del doble carta deben tener la misma fecha")
	}
}

func TestMapSalidasPitcher(t *testing.T) {
	json := []byte(`{"stats":[{"splits":[
		{"date":"2025-07-04","opponent":{"id":147},"stat":{
			"inningsPitched":"6.0","earnedRuns":3,"baseOnBalls":2,"hits":5,"wins":1,"losses":0}},
		{"date":"2025-06-28","opponent":{"id":111},"stat":{
			"inningsPitched":"4.2","earnedRuns":2,"baseOnBalls":1,"hits":4,"wins":0,"losses":1}}
	]}]}`)

	salidas, err := MapSalidasPitcher(json, 608337)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if len(salidas) != 2 {
		t.Fatalf("esperaba 2 salidas, got %d", len(salidas))
	}
	s := salidas[0]
	if s.PitcherID != 608337 || s.RivalID != 147 {
		t.Errorf("ids inesperados: %+v", s)
	}
	if s.Fecha.Format(formatoFecha) != "2025-07-04" {
		t.Errorf("fecha = %s, want 2025-07-04", s.Fecha.Format(formatoFecha))
	}
	if !s.Ganado || s.Perdido {
		t.Errorf("decisión inesperada: %+v", s)
	}
	if s.IP != 6 {
		t.Errorf("IP = %v, want 6", s.IP)
	}
	// 4.2 entradas = 4 = 4.6667
	if salidas[1].IP < 4.66 || salidas[1].IP > 4.67 {
		t.Errorf("IP 4.2 = %v, want ~4.667", salidas[1].IP)
	}
}

func TestParseInningsPitched(t *testing.T) {
	casos := []struct {
		entrada string
		want    float64
		ok      bool
	}{
		{"145.0", 145, true},
		{"6", 6, true},
		{"4.1", 4.3333333, true},
		{"4.2", 4.6666666, true},
		{"0.1", 0.3333333, true},
		{"", 0, true},
		{"abc", 0, false},
	}
	for _, c := range casos {
		got, err := parseInningsPitched(c.entrada)
		if c.ok && err != nil {
			t.Errorf("parseInningsPitched(%q) error inesperado: %v", c.entrada, err)
			continue
		}
		if !c.ok {
			if err == nil {
				t.Errorf("parseInningsPitched(%q) esperaba error", c.entrada)
			}
			continue
		}
		if diff := got - c.want; diff > 0.001 || diff < -0.001 {
			t.Errorf("parseInningsPitched(%q) = %v, want %v", c.entrada, got, c.want)
		}
	}
}

func TestMapTemporadasCarrera(t *testing.T) {
	json := []byte(`{"stats":[{"splits":[{"season":"2018"},{"season":"2019"},{"season":"2019"},{"season":"2025"}]}]}`)
	temporadas, err := mapTemporadasCarrera(json)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if len(temporadas) != 3 {
		t.Fatalf("esperaba 3 temporadas únicas, got %v", temporadas)
	}
}
