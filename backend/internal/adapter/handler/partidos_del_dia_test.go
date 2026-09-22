package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/iosif/ms-backend/internal/adapter/dto"
	"github.com/iosif/ms-backend/internal/adapter/mlbapi"
	"github.com/iosif/ms-backend/internal/usecase"
)

// --- Fixtures del servidor mock de la MLB Stats API ---

const gameLogBateo = `{"stats":[{"splits":[
{"date":"2026-09-01","isHome":true,"isWin":true,"stat":{"runs":5,"hits":8,"baseOnBalls":3,"hitByPitch":0,"atBats":34,"totalBases":12,"sacFlies":1}},
{"date":"2026-09-06","isHome":true,"isWin":true,"stat":{"runs":4,"hits":7,"baseOnBalls":2,"hitByPitch":1,"atBats":32,"totalBases":11,"sacFlies":0}},
{"date":"2026-09-09","isHome":false,"isWin":false,"stat":{"runs":2,"hits":6,"baseOnBalls":4,"hitByPitch":0,"atBats":30,"totalBases":8,"sacFlies":0}},
{"date":"2026-09-11","isHome":true,"isWin":true,"stat":{"runs":6,"hits":9,"baseOnBalls":3,"hitByPitch":0,"atBats":36,"totalBases":14,"sacFlies":1}},
{"date":"2026-09-12","isHome":true,"isWin":true,"stat":{"runs":3,"hits":5,"baseOnBalls":1,"hitByPitch":0,"atBats":28,"totalBases":6,"sacFlies":0}}
]}]}`

const salidas2026 = `{"stats":[{"splits":[
{"date":"2026-08-20","opponent":{"id":147},"stat":{"inningsPitched":"6.0","earnedRuns":2,"baseOnBalls":1,"hits":5,"wins":1,"losses":0}},
{"date":"2026-09-01","opponent":{"id":200},"stat":{"inningsPitched":"5.0","earnedRuns":3,"baseOnBalls":2,"hits":6,"wins":0,"losses":1}},
{"date":"2026-09-06","opponent":{"id":147},"stat":{"inningsPitched":"6.0","earnedRuns":1,"baseOnBalls":1,"hits":4,"wins":1,"losses":0}},
{"date":"2026-09-11","opponent":{"id":200},"stat":{"inningsPitched":"7.0","earnedRuns":2,"baseOnBalls":0,"hits":3,"wins":1,"losses":0}},
{"date":"2026-09-13","opponent":{"id":200},"stat":{"inningsPitched":"5.0","earnedRuns":4,"baseOnBalls":3,"hits":7,"wins":0,"losses":1}}
]}]}`

const salidas2025 = `{"stats":[{"splits":[
{"date":"2025-06-01","opponent":{"id":200},"stat":{"inningsPitched":"6.0","earnedRuns":3,"baseOnBalls":2,"hits":5,"wins":0,"losses":1}}
]}]}`

const salidas2024 = `{"stats":[{"splits":[
{"date":"2024-05-01","opponent":{"id":200},"stat":{"inningsPitched":"5.0","earnedRuns":2,"baseOnBalls":1,"hits":4,"wins":1,"losses":0}}
]}]}`

const temporadas900 = `{"stats":[{"splits":[{"season":"2024"},{"season":"2025"},{"season":"2026"}]}]}`

const sinDatos = `{"stats":[]}`

// scheduleFechaJSON devuelve los partidos de una fecha, como la API: si la fecha pedida
// no es la del fixture, no hay partidos.
func scheduleFechaJSON(temporada int, fecha string) []byte {
	if fecha != fmt.Sprintf("%d-09-11", temporada) {
		return []byte(`{"dates":[]}`)
	}
	return []byte(fmt.Sprintf(`{"dates":[{"games":[
{"gamePk":1,"officialDate":"%d-09-11","gameDate":"%d-09-11T23:10:00Z",
 "status":{"abstractGameState":"Final","detailedState":"Final"},
 "linescore":{"balls":1,"strikes":2,"outs":2,"currentInning":9,"inningState":"Bottom",
  "offense":{"second":{"id":1},"batter":{"fullName":"Bateador Final"},"pitcher":{"fullName":"Lanzador Final"}},
  "teams":{"home":{"hits":6,"errors":0},"away":{"hits":16,"errors":1}}},
 "teams":{
  "away":{"team":{"id":200,"name":"Visitante","abbreviation":"VIS","league":{"id":103},"division":{"id":201}},"score":3,
          "probablePitcher":{"id":901,"fullName":"Pitcher Vis"}},
  "home":{"team":{"id":100,"name":"Local","abbreviation":"LOC","league":{"id":103},"division":{"id":201}},"score":5,
          "probablePitcher":{"id":900,"fullName":"Pitcher Loc"}}
 }},
{"gamePk":2,"officialDate":"%d-09-11","gameDate":"%d-09-11T20:05:00Z",
 "status":{"abstractGameState":"Preview","detailedState":"Scheduled"},
 "teams":{
  "away":{"team":{"id":400,"name":"Otro Vis","abbreviation":"OVI","league":{"id":104},"division":{"id":204}}},
  "home":{"team":{"id":300,"name":"Otro Loc","abbreviation":"OLO","league":{"id":104},"division":{"id":204}}}
 }},
{"gamePk":3,"officialDate":"%d-09-11","gameDate":"%d-09-11T18:40:00Z",
 "status":{"abstractGameState":"Live","detailedState":"In Progress"},
 "linescore":{"balls":3,"strikes":1,"outs":0,"currentInning":5,"inningState":"Top",
  "offense":{"first":{"id":2},"team":{"id":600},"batter":{"fullName":"Keibert Ruiz"},"pitcher":{"id":9010,"fullName":"Relevista Vis"}},
  "defense":{"team":{"id":500},"pitcher":{"id":9000,"fullName":"Relevista Loc"}},
  "teams":{"home":{"hits":4,"errors":0},"away":{"hits":7,"errors":2}}},
 "teams":{
  "away":{"team":{"id":600,"name":"Vivo Vis","abbreviation":"VVI","league":{"id":104},"division":{"id":204}},"score":2,
          "probablePitcher":{"id":901,"fullName":"Abridor Vis"}},
  "home":{"team":{"id":500,"name":"Vivo Loc","abbreviation":"VLO","league":{"id":104},"division":{"id":204}},"score":1,
          "probablePitcher":{"id":900,"fullName":"Abridor Loc"}}
 }}
]}]}`, temporada, temporada, temporada, temporada, temporada, temporada))
}

func idDeRuta(path string) int {
	partes := strings.Split(strings.Trim(path, "/"), "/")
	if len(partes) < 2 {
		return 0
	}
	id, _ := strconv.Atoi(partes[1])
	return id
}

func mockMLBPartidos() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		q := r.URL.Query()
		id := idDeRuta(r.URL.Path)

		switch {
		case r.URL.Path == "/schedule":
			temporada, _ := strconv.Atoi(q.Get("season"))
			_, _ = w.Write(scheduleFechaJSON(temporada, q.Get("date")))
		case strings.HasPrefix(r.URL.Path, "/teams/") && strings.Contains(r.URL.Path, "/stats"):
			if id == 100 || id == 200 {
				_, _ = w.Write([]byte(gameLogBateo))
				return
			}
			_, _ = w.Write([]byte(sinDatos))
		case strings.HasPrefix(r.URL.Path, "/people/"):
			_, _ = w.Write(respuestaDePitcher(id, q))
		default:
			http.NotFound(w, r)
		}
	})
}

func respuestaDePitcher(id int, q map[string][]string) []byte {
	if id != 900 {
		return []byte(sinDatos)
	}
	switch primera(q["stats"]) {
	case "yearByYear":
		return []byte(temporadas900)
	case "gameLog":
		switch primera(q["season"]) {
		case "2024":
			return []byte(salidas2024)
		case "2025":
			return []byte(salidas2025)
		case "2026":
			return []byte(salidas2026)
		}
	}
	return []byte(sinDatos)
}

func primera(valores []string) string {
	if len(valores) == 0 {
		return ""
	}
	return valores[0]
}

// --- Utilidades de prueba ---

func handlersDePrueba(t *testing.T, api http.Handler) (*PartidosDelDiaHandler, *DetallePartidoHandler, func()) {
	t.Helper()
	srv := httptest.NewServer(api)
	cliente := mlbapi.NewClient(srv.URL)
	uc := usecase.NuevoObtenerPartidosDelDia(cliente, cliente, cliente)

	lista := NuevoPartidosDelDiaHandler(uc)
	detalle := NuevoDetallePartidoHandler(uc)
	ahora := func() time.Time { return time.Date(2026, 9, 13, 12, 0, 0, 0, time.UTC) }
	lista.ahora = ahora
	detalle.ahora = ahora

	return lista, detalle, srv.Close
}

func pedirPartidos(h http.Handler, query string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/api/partidos?"+query, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func pedirDetalle(h http.Handler, id, query string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/api/partidos/"+id+"/detalle?"+query, nil)
	req.SetPathValue("id", id)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func partidosDe(t *testing.T, rec *httptest.ResponseRecorder) dto.PartidosResponse {
	t.Helper()
	var respuesta dto.PartidosResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &respuesta); err != nil {
		t.Fatalf("respuesta no es JSON válido: %v\n%s", err, rec.Body.String())
	}
	return respuesta
}

func detalleDe(t *testing.T, rec *httptest.ResponseRecorder) dto.DetallePartidoResponse {
	t.Helper()
	var respuesta dto.DetallePartidoResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &respuesta); err != nil {
		t.Fatalf("respuesta no es JSON válido: %v\n%s", err, rec.Body.String())
	}
	return respuesta
}

// --- Lista de partidos ---

func TestPartidosLista(t *testing.T) {
	lista, _, cerrar := handlersDePrueba(t, mockMLBPartidos())
	defer cerrar()

	t.Run("H1: devuelve los partidos de la fecha", func(t *testing.T) {
		rec := pedirPartidos(lista, "fecha=2026-09-11&temporada=2026")
		if rec.Code != http.StatusOK {
			t.Fatalf("código = %d, want 200 (%s)", rec.Code, rec.Body.String())
		}
		if got := len(partidosDe(t, rec).Partidos); got != 3 {
			t.Errorf("partidos = %d, want 3", got)
		}
	})

	t.Run("H2: temporada anterior", func(t *testing.T) {
		rec := pedirPartidos(lista, "fecha=2025-09-11&temporada=2025")
		if rec.Code != http.StatusOK {
			t.Fatalf("código = %d, want 200", rec.Code)
		}
	})

	t.Run("H3: fecha sin partidos", func(t *testing.T) {
		rec := pedirPartidos(lista, "fecha=2026-09-10&temporada=2026")
		if rec.Code != http.StatusOK {
			t.Fatalf("código = %d, want 200", rec.Code)
		}
		if got := len(partidosDe(t, rec).Partidos); got != 0 {
			t.Errorf("partidos = %d, want 0", got)
		}
	})
}

func TestPartidosListaEstructura(t *testing.T) {
	lista, _, cerrar := handlersDePrueba(t, mockMLBPartidos())
	defer cerrar()

	respuesta := partidosDe(t, pedirPartidos(lista, "fecha=2026-09-11&temporada=2026"))
	if len(respuesta.Partidos) != 3 {
		t.Fatalf("partidos = %d, want 3", len(respuesta.Partidos))
	}

	t.Run("S1: equipos con nombre, abreviatura, logo y color", func(t *testing.T) {
		local := respuesta.Partidos[0].Local
		if local.Nombre != "Local" || local.Abreviatura != "LOC" {
			t.Errorf("local inesperado: %+v", local)
		}
		if !strings.Contains(local.LogoURL, "/100.svg") {
			t.Errorf("logo inesperado: %q", local.LogoURL)
		}
		if local.Color == "" {
			t.Error("falta el color del equipo")
		}
	})

	t.Run("S2: estado, hora de inicio y marcador", func(t *testing.T) {
		final := respuesta.Partidos[0]
		if final.Estado != "Final" {
			t.Errorf("estado = %q, want Final", final.Estado)
		}
		if final.Inicio == "" {
			t.Error("falta la hora de inicio")
		}
		if final.LineaLocal.Carreras != 5 || final.LineaVisitante.Carreras != 3 {
			t.Errorf("marcador = %d-%d, want 5-3", final.LineaLocal.Carreras, final.LineaVisitante.Carreras)
		}
		if final.LineaLocal.Hits != 6 || final.LineaVisitante.Errores != 1 {
			t.Errorf("líneas inesperadas: local %+v visitante %+v", final.LineaLocal, final.LineaVisitante)
		}
		if respuesta.Partidos[1].Estado != "Programado" {
			t.Errorf("estado del segundo = %q, want Programado", respuesta.Partidos[1].Estado)
		}
	})

	t.Run("S3: el estado en vivo solo aparece en partidos en progreso", func(t *testing.T) {
		if respuesta.Partidos[0].EnVivo != nil {
			t.Error("un partido final no debe traer estado en vivo")
		}
		if respuesta.Partidos[1].EnVivo != nil {
			t.Error("un partido programado no debe traer estado en vivo")
		}

		enVivo := respuesta.Partidos[2].EnVivo
		if enVivo == nil {
			t.Fatal("un partido en progreso debe traer estado en vivo")
		}
		if !enVivo.Bases.Primera || enVivo.Bases.Segunda || enVivo.Bases.Tercera {
			t.Errorf("bases inesperadas: %+v", enVivo.Bases)
		}
		if enVivo.Balls != 3 || enVivo.Strikes != 1 || enVivo.Outs != 0 {
			t.Errorf("conteo inesperado: balls=%d strikes=%d outs=%d", enVivo.Balls, enVivo.Strikes, enVivo.Outs)
		}
		if enVivo.Inning != 5 || !enVivo.Alta {
			t.Errorf("inning inesperado: %d alta=%v", enVivo.Inning, enVivo.Alta)
		}
		if enVivo.Bateador != "Keibert Ruiz" || enVivo.Lanzador != "Relevista Loc" {
			t.Errorf("bateador/lanzador inesperados: %q / %q", enVivo.Bateador, enVivo.Lanzador)
		}
		if enVivo.PitcherLocalID != 9000 || enVivo.PitcherVisitanteID != 9010 {
			t.Errorf("pitchers vigentes inesperados: %d / %d", enVivo.PitcherLocalID, enVivo.PitcherVisitanteID)
		}
	})
}

// --- Detalle del partido ---

func TestPartidoDetalle(t *testing.T) {
	_, detalle, cerrar := handlersDePrueba(t, mockMLBPartidos())
	defer cerrar()

	rec := pedirDetalle(detalle, "1", "fecha=2026-09-11&temporada=2026")
	if rec.Code != http.StatusOK {
		t.Fatalf("código = %d, want 200 (%s)", rec.Code, rec.Body.String())
	}
	respuesta := detalleDe(t, rec)

	t.Run("TE1/TE2: racha y badges", func(t *testing.T) {
		// El equipo perdió el 09-09 y el partido que se mira es el 09-11: la racha con
		// la que llegaba era de una derrota.
		if respuesta.StatsLocal.Racha != "P1" {
			t.Errorf("racha = %q, want P1", respuesta.StatsLocal.Racha)
		}
		badges := respuesta.StatsLocal.Badges
		if len(badges) != 3 || badges[0] != "P" || badges[1] != "G" {
			t.Errorf("badges inesperados: %v", badges)
		}
	})

	t.Run("TE4/TE6: carreras y OPS", func(t *testing.T) {
		// Promedio de los tres partidos anteriores al que se mira (09-01, 09-06 y 09-09).
		if respuesta.StatsLocal.Carreras != "3.7" {
			t.Errorf("carreras = %q, want 3.7", respuesta.StatsLocal.Carreras)
		}
		if respuesta.StatsLocal.OPS != ".613" {
			t.Errorf("OPS = %q, want .613", respuesta.StatsLocal.OPS)
		}
	})

	t.Run("PE1/PE2: récord del pitcher", func(t *testing.T) {
		pitcher := respuesta.PitcherLocal
		if pitcher.Nombre != "Pitcher Loc" {
			t.Errorf("nombre = %q", pitcher.Nombre)
		}
		if pitcher.Record.Temp != "2-1" {
			t.Errorf("récord de temporada = %q, want 2-1", pitcher.Record.Temp)
		}
		if pitcher.Record.VsR != "1-2" {
			t.Errorf("récord contra el rival = %q, want 1-2", pitcher.Record.VsR)
		}
	})

	t.Run("PE3/PE4: ERA", func(t *testing.T) {
		if respuesta.PitcherLocal.ERA.Ult3 != "3.18" {
			t.Errorf("ERA últimas 3 = %q, want 3.18", respuesta.PitcherLocal.ERA.Ult3)
		}
		if respuesta.PitcherLocal.ERA.VsR != "4.50" {
			t.Errorf("ERA contra el rival = %q, want 4.50", respuesta.PitcherLocal.ERA.VsR)
		}
	})

	t.Run("PE5/PE6: WHIP", func(t *testing.T) {
		if respuesta.PitcherLocal.WHIP.Ult3 != "1.12" {
			t.Errorf("WHIP últimas 3 = %q, want 1.12", respuesta.PitcherLocal.WHIP.Ult3)
		}
		if respuesta.PitcherLocal.WHIP.VsR != "1.25" {
			t.Errorf("WHIP contra el rival = %q, want 1.25", respuesta.PitcherLocal.WHIP.VsR)
		}
	})

	t.Run("PE10: abridor ausente", func(t *testing.T) {
		sinAbridor := detalleDe(t, pedirDetalle(detalle, "2", "fecha=2026-09-11&temporada=2026"))
		if sinAbridor.PitcherLocal.Nombre != "Por anunciar" {
			t.Errorf("nombre = %q, want Por anunciar", sinAbridor.PitcherLocal.Nombre)
		}
	})

	t.Run("PE9: pitcher sin salidas", func(t *testing.T) {
		pitcher := respuesta.PitcherVisitante
		if pitcher.Record.Temp != "0-0" {
			t.Errorf("récord = %q, want 0-0", pitcher.Record.Temp)
		}
		if pitcher.ERA.Ult3 != "N/A" || pitcher.ERA.VsR != "N/A" {
			t.Errorf("ERA = %q/%q, want N/A/N/A", pitcher.ERA.Ult3, pitcher.ERA.VsR)
		}
		if pitcher.WHIP.Ult3 != "N/A" || pitcher.WHIP.VsR != "N/A" {
			t.Errorf("WHIP = %q/%q, want N/A/N/A", pitcher.WHIP.Ult3, pitcher.WHIP.VsR)
		}
	})

	t.Run("PIT1: en un partido en vivo se usa el pitcher actual, no el anunciado", func(t *testing.T) {
		// El abridor anunciado del equipo local es el 900 (3-1, ERA 3.00). En vivo
		// lanza el 9000, para el que no hay datos: el detalle debe reflejar al 9000.
		enVivo := detalleDe(t, pedirDetalle(detalle, "3", "fecha=2026-09-11&temporada=2026"))
		if enVivo.PitcherLocal.Nombre != "Relevista Loc" {
			t.Errorf("pitcher local = %q, want Relevista Loc", enVivo.PitcherLocal.Nombre)
		}
		if enVivo.PitcherLocal.Record.Temp != "0-0" {
			t.Errorf("récord = %q, want 0-0 (no debe usar los datos del abridor)", enVivo.PitcherLocal.Record.Temp)
		}
		if enVivo.PitcherVisitante.Nombre != "Relevista Vis" {
			t.Errorf("pitcher visitante = %q, want Relevista Vis", enVivo.PitcherVisitante.Nombre)
		}
	})

	t.Run("PIT2: en un partido final se usa el abridor anunciado", func(t *testing.T) {
		final := detalleDe(t, pedirDetalle(detalle, "1", "fecha=2026-09-11&temporada=2026"))
		if final.PitcherLocal.Nombre != "Pitcher Loc" {
			t.Errorf("pitcher local = %q, want Pitcher Loc", final.PitcherLocal.Nombre)
		}
	})

	t.Run("PE8: sin enfrentamientos contra el rival", func(t *testing.T) {
		if respuesta.PitcherVisitante.Record.VsR != "N/A" {
			t.Errorf("récord contra el rival = %q, want N/A", respuesta.PitcherVisitante.Record.VsR)
		}
	})

	t.Run("B1: las estadísticas del equipo son las previas al partido", func(t *testing.T) {
		// Incluyendo el partido que se mira (09-11) el promedio sería 4.0.
		if respuesta.StatsLocal.Carreras != "3.7" {
			t.Errorf("carreras = %q, want 3.7", respuesta.StatsLocal.Carreras)
		}
	})

	t.Run("B2/B3: las estadísticas del pitcher son las previas al partido", func(t *testing.T) {
		// Sin el partido que se mira (09-11) ni el posterior (09-13).
		if respuesta.PitcherLocal.ERA.Ult3 != "3.18" {
			t.Errorf("ERA = %q, want 3.18", respuesta.PitcherLocal.ERA.Ult3)
		}
		if respuesta.PitcherLocal.Record.Temp != "2-1" {
			t.Errorf("récord = %q, want 2-1", respuesta.PitcherLocal.Record.Temp)
		}
	})

	t.Run("CR1/CR2/CR3: carrera completa contra el rival, hasta el día anterior", func(t *testing.T) {
		// Suma 2024, 2025 y las salidas de 2026 anteriores al partido. Incluyendo el
		// propio partido, la ERA sería 3.91 y el récord 2-2.
		if respuesta.PitcherLocal.ERA.VsR != "4.50" {
			t.Errorf("ERA contra el rival = %q, want 4.50 (carrera completa hasta el día anterior)", respuesta.PitcherLocal.ERA.VsR)
		}
		// Con salidas contra otros rivales, el WHIP cambiaría.
		if respuesta.PitcherLocal.WHIP.VsR != "1.25" {
			t.Errorf("WHIP contra el rival = %q, want 1.25", respuesta.PitcherLocal.WHIP.VsR)
		}
		if respuesta.PitcherLocal.Record.VsR != "1-2" {
			t.Errorf("récord contra el rival = %q, want 1-2", respuesta.PitcherLocal.Record.VsR)
		}
	})
}

// --- Errores ---

func TestPartidosErrores(t *testing.T) {
	lista, detalle, cerrar := handlersDePrueba(t, mockMLBPartidos())
	defer cerrar()

	casos := []struct {
		nombre  string
		rec     *httptest.ResponseRecorder
		codigo  int
		mensaje string
	}{
		{"E1: fecha inválida", pedirPartidos(lista, "fecha=2026-13-01"), http.StatusBadRequest, "fecha inválida"},
		{"E2: fecha futura", pedirPartidos(lista, "fecha=2030-01-01"), http.StatusBadRequest, "fecha no puede ser posterior a hoy"},
		{"E3: sin fecha", pedirPartidos(lista, "temporada=2026"), http.StatusBadRequest, "parámetros requeridos"},
		{"E4: identificador no numérico", pedirDetalle(detalle, "abc", "fecha=2026-09-11"), http.StatusBadRequest, "identificador de partido inválido"},
		{"E5: partido inexistente", pedirDetalle(detalle, "999", "fecha=2026-09-11"), http.StatusNotFound, "partido no encontrado"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if c.rec.Code != c.codigo {
				t.Fatalf("código = %d, want %d", c.rec.Code, c.codigo)
			}
			if got := mensajeError(t, c.rec); got != c.mensaje {
				t.Errorf("mensaje = %q, want %q", got, c.mensaje)
			}
		})
	}

	t.Run("E6: API caída", func(t *testing.T) {
		listaCaida, _, cerrarCaido := handlersDePrueba(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer cerrarCaido()

		rec := pedirPartidos(listaCaida, "fecha=2026-09-11&temporada=2026")
		if rec.Code != http.StatusBadGateway {
			t.Fatalf("código = %d, want 502", rec.Code)
		}
		if got := mensajeError(t, rec); got != "error al consultar la API" {
			t.Errorf("mensaje = %q", got)
		}
	})
}
