package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/iosif/ms-backend/internal/adapter/dto"
	"github.com/iosif/ms-backend/internal/adapter/mlbapi"
	"github.com/iosif/ms-backend/internal/usecase"
)

// --- Fixtures del servidor mock de la MLB Stats API ---

type fixtureEquipo struct {
	ID         int
	LigaID     int
	DivisionID int
}

func equiposFixture() []fixtureEquipo {
	var equipos []fixtureEquipo
	for i := 0; i < 15; i++ {
		division := 201
		switch {
		case i >= 10:
			division = 200
		case i >= 5:
			division = 202
		}
		equipos = append(equipos, fixtureEquipo{ID: 100 + i, LigaID: 103, DivisionID: division})
	}
	for i := 0; i < 15; i++ {
		division := 204
		switch {
		case i >= 10:
			division = 203
		case i >= 5:
			division = 205
		}
		equipos = append(equipos, fixtureEquipo{ID: 200 + i, LigaID: 104, DivisionID: division})
	}
	return equipos
}

// esLider marca al equipo con mejor récord de cada división en el fixture.
func esLider(equipoID int) bool {
	switch equipoID {
	case 100, 105, 110, 200, 205, 210:
		return true
	default:
		return false
	}
}

// sinPartidos marca un equipo que no juega: sirve para el caso de ventana vacía.
const equipoSinPartidos = 114

type juegoFixture struct {
	fecha string
	local bool
	gana  bool
}

func juegosDeEquipo(equipoID, temporada int) []juegoFixture {
	if equipoID == equipoSinPartidos {
		return nil
	}
	ganaTodo := esLider(equipoID)
	juegos := []juegoFixture{
		{fmt.Sprintf("%d-05-01", temporada), true, true},
		{fmt.Sprintf("%d-09-01", temporada), false, false},
		{fmt.Sprintf("%d-09-06", temporada), true, true},
		{fmt.Sprintf("%d-09-09", temporada), true, true},
		{fmt.Sprintf("%d-09-11", temporada), false, false},
		{fmt.Sprintf("%d-09-12", temporada), true, true},
	}
	if ganaTodo {
		for i := range juegos {
			juegos[i].gana = true
		}
	}
	return juegos
}

type mockTeam struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type mockTeamRef struct {
	Team  mockTeam `json:"team"`
	Score int      `json:"score"`
}

type mockStatus struct {
	AbstractGameState string `json:"abstractGameState"`
	DetailedState     string `json:"detailedState"`
}

type mockGame struct {
	GamePk       int        `json:"gamePk"`
	OfficialDate string     `json:"officialDate"`
	Status       mockStatus `json:"status"`
	Teams        struct {
		Away mockTeamRef `json:"away"`
		Home mockTeamRef `json:"home"`
	} `json:"teams"`
}

type mockDate struct {
	Games []mockGame `json:"games"`
}

func nombre(equipoID int) string {
	return fmt.Sprintf("Equipo %d", equipoID)
}

func teamsFixtureJSON() []byte {
	type liga struct {
		ID int `json:"id"`
	}
	type division struct {
		ID int `json:"id"`
	}
	type equipo struct {
		ID           int      `json:"id"`
		Name         string   `json:"name"`
		Abbreviation string   `json:"abbreviation"`
		League       liga     `json:"league"`
		Division     division `json:"division"`
	}
	var equipos []equipo
	for _, e := range equiposFixture() {
		equipos = append(equipos, equipo{
			ID:           e.ID,
			Name:         nombre(e.ID),
			Abbreviation: fmt.Sprintf("E%d", e.ID),
			League:       liga{ID: e.LigaID},
			Division:     division{ID: e.DivisionID},
		})
	}
	cuerpo, _ := json.Marshal(map[string]any{"teams": equipos})
	return cuerpo
}

func scheduleFixtureJSON(ligaID, temporada int) []byte {
	var fechas []mockDate
	for _, equipo := range equiposFixture() {
		if equipo.LigaID != ligaID {
			continue
		}
		for i, juego := range juegosDeEquipo(equipo.ID, temporada) {
			fechas = append(fechas, mockDate{Games: []mockGame{partidoFixture(equipo.ID, i, juego)}})
		}
	}
	cuerpo, _ := json.Marshal(map[string]any{"dates": fechas})
	return cuerpo
}

// partidoFixture arma un partido del equipo dado contra un rival ajeno a la liga.
func partidoFixture(equipoID, indice int, j juegoFixture) mockGame {
	rival := 500 + equipoID
	propio := mockTeam{ID: equipoID, Name: nombre(equipoID)}
	otro := mockTeam{ID: rival, Name: nombre(rival)}

	var away, home mockTeamRef
	if j.local {
		home = mockTeamRef{Team: propio, Score: marcador(j.gana)}
		away = mockTeamRef{Team: otro, Score: marcador(!j.gana)}
	} else {
		away = mockTeamRef{Team: propio, Score: marcador(j.gana)}
		home = mockTeamRef{Team: otro, Score: marcador(!j.gana)}
	}

	juego := mockGame{
		GamePk:       equipoID*100 + indice,
		OfficialDate: j.fecha,
		Status:       mockStatus{AbstractGameState: "Final", DetailedState: "Final"},
	}
	juego.Teams.Away = away
	juego.Teams.Home = home
	return juego
}

func marcador(gana bool) int {
	if gana {
		return 5
	}
	return 3
}

// standingsFixtureJSON clasifica a tres equipos: uno campeón de división, uno
// clasificado y uno eliminado. El resto no tiene situación decidida.
const standingsFixtureJSON = `{"records":[{"teamRecords":[
{"team":{"id":100},"divisionChamp":true,"clinched":true,"wildCardEliminationNumber":"-"},
{"team":{"id":101},"divisionChamp":false,"clinched":true,"wildCardEliminationNumber":"-"},
{"team":{"id":102},"divisionChamp":false,"clinched":false,"wildCardEliminationNumber":"E"}
]}]}`

func mockMLB() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		temporada, _ := strconv.Atoi(r.URL.Query().Get("season"))
		switch r.URL.Path {
		case "/teams":
			_, _ = w.Write(teamsFixtureJSON())
		case "/standings":
			_, _ = w.Write([]byte(standingsFixtureJSON))
		case "/schedule":
			ligaID, _ := strconv.Atoi(r.URL.Query().Get("leagueId"))
			_, _ = w.Write(scheduleFixtureJSON(ligaID, temporada))
		default:
			http.NotFound(w, r)
		}
	})
}

func mockMLBCaido() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/teams" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(teamsFixtureJSON())
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
	})
}

// --- Utilidades de prueba ---

func handlerDePrueba(t *testing.T, api http.Handler) (*PosicionesHandler, func()) {
	t.Helper()
	srv := httptest.NewServer(api)
	cliente := mlbapi.NewClient(srv.URL)
	uc := usecase.NuevoObtenerPosiciones(cliente, cliente)
	h := NuevoPosicionesHandler(uc)
	h.ahora = func() time.Time { return time.Date(2026, 9, 13, 12, 0, 0, 0, time.UTC) }
	return h, srv.Close
}

func pedir(h http.Handler, query string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/api/posiciones?"+query, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func posicionesDe(t *testing.T, rec *httptest.ResponseRecorder) dto.PosicionesResponse {
	t.Helper()
	var respuesta dto.PosicionesResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &respuesta); err != nil {
		t.Fatalf("respuesta no es JSON válido: %v\n%s", err, rec.Body.String())
	}
	return respuesta
}

func mensajeError(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var cuerpo struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &cuerpo); err != nil {
		t.Fatalf("respuesta de error no es JSON válido: %v", err)
	}
	return cuerpo.Error
}

func buscarEquipo(t *testing.T, filas []dto.EquipoPosicionDTO, abreviatura string) dto.EquipoPosicionDTO {
	t.Helper()
	for _, fila := range filas {
		if fila.Abreviatura == abreviatura {
			return fila
		}
	}
	t.Fatalf("no se encontró el equipo %s", abreviatura)
	return dto.EquipoPosicionDTO{}
}

// --- Casos válidos ---

func TestHandlerPosicionesCasosValidos(t *testing.T) {
	h, cerrar := handlerDePrueba(t, mockMLB())
	defer cerrar()

	casos := []struct {
		nombre string
		query  string
		liga   string
	}{
		{"H1: AL temporada", "liga=AL&temporada=2026&fecha=2026-09-11&ventana=temporada", "E100"},
		{"H2: NL temporada", "liga=NL&temporada=2026&fecha=2026-09-11&ventana=temporada", "E200"},
		{"H3: AL 7 días", "liga=AL&temporada=2026&fecha=2026-09-11&ventana=7", "E100"},
		{"H4: AL 2025", "liga=AL&temporada=2025&fecha=2025-07-15&ventana=5", "E100"},
		{"H5: AL 3 días", "liga=AL&temporada=2026&fecha=2026-09-11&ventana=3", "E100"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			rec := pedir(h, c.query)
			if rec.Code != http.StatusOK {
				t.Fatalf("código = %d, want 200 (%s)", rec.Code, rec.Body.String())
			}
			respuesta := posicionesDe(t, rec)
			if len(respuesta.TablaGeneral) != 15 {
				t.Errorf("tabla general = %d equipos, want 15", len(respuesta.TablaGeneral))
			}
			buscarEquipo(t, respuesta.TablaGeneral, c.liga)
		})
	}
}

func TestHandlerPosicionesEstructura(t *testing.T) {
	h, cerrar := handlerDePrueba(t, mockMLB())
	defer cerrar()

	rec := pedir(h, "liga=AL&temporada=2026&fecha=2026-09-11&ventana=temporada")
	respuesta := posicionesDe(t, rec)

	t.Run("H6: tabla general de 15", func(t *testing.T) {
		if len(respuesta.TablaGeneral) != 15 {
			t.Errorf("got %d, want 15", len(respuesta.TablaGeneral))
		}
	})

	t.Run("H7: columnas presentes", func(t *testing.T) {
		lider := buscarEquipo(t, respuesta.TablaGeneral, "E100")
		// La fecha es el 09-11, que no entra: quedan los partidos del 05-01, 09-01, 09-06
		// y 09-09.
		if lider.Ganados != 4 || lider.Perdidos != 0 {
			t.Errorf("líder G-P = %d-%d, want 4-0", lider.Ganados, lider.Perdidos)
		}
		if lider.PCT != "1.000" {
			t.Errorf("PCT = %q, want 1.000", lider.PCT)
		}
		if lider.Racha != "G4" {
			t.Errorf("Racha = %q, want G4", lider.Racha)
		}
		if lider.Casa != "3-0" {
			t.Errorf("Casa = %q, want 3-0", lider.Casa)
		}
		if lider.Vis != "1-0" {
			t.Errorf("Vis = %q, want 1-0", lider.Vis)
		}
		if lider.LogoURL == "" || lider.Color == "" {
			t.Errorf("faltan logo o color: %+v", lider)
		}
	})

	t.Run("H8/H9: tres divisiones de 5", func(t *testing.T) {
		divisiones := respuesta.Divisiones
		for nombre, equipos := range map[string][]dto.EquipoPosicionDTO{
			"este": divisiones.Este, "central": divisiones.Central, "oeste": divisiones.Oeste,
		} {
			if len(equipos) != 5 {
				t.Errorf("división %s = %d equipos, want 5", nombre, len(equipos))
			}
		}
	})

	t.Run("H10: el líder tiene PA vacío o cero", func(t *testing.T) {
		lider := buscarEquipo(t, respuesta.Divisiones.Este, "E100")
		if lider.PA != "—" && lider.PA != "0.0" {
			t.Errorf("PA del líder = %q, want — o 0.0", lider.PA)
		}
	})

	t.Run("H11: situación en la carrera por los playoffs", func(t *testing.T) {
		casos := map[string]string{"E100": "z", "E101": "y", "E102": "e", "E103": ""}
		for abreviatura, esperado := range casos {
			equipo := buscarEquipo(t, respuesta.TablaGeneral, abreviatura)
			if equipo.Acceso != esperado {
				t.Errorf("acceso de %s = %q, want %q", abreviatura, equipo.Acceso, esperado)
			}
		}
		delEste := buscarEquipo(t, respuesta.Divisiones.Este, "E100")
		if delEste.Acceso != "z" {
			t.Errorf("acceso del líder en su división = %q, want z", delEste.Acceso)
		}
	})

	t.Run("H12: con ventana activa no se consulta la clasificación", func(t *testing.T) {
		siete := posicionesDe(t, pedir(h, "liga=AL&temporada=2026&fecha=2026-09-11&ventana=7"))
		for _, equipo := range siete.TablaGeneral {
			if equipo.Acceso != "" {
				t.Errorf("el equipo %s trae acceso %q con ventana activa", equipo.Abreviatura, equipo.Acceso)
			}
		}
	})
}

// --- Errores ---

func TestHandlerPosicionesErrores(t *testing.T) {
	h, cerrar := handlerDePrueba(t, mockMLB())
	defer cerrar()

	casos := []struct {
		nombre  string
		query   string
		codigo  int
		mensaje string
	}{
		{"E1: liga inválida", "liga=XX&temporada=2026&fecha=2026-09-11", http.StatusBadRequest, "liga inválida"},
		{"E2: ventana inválida", "ventana=10&fecha=2026-09-11", http.StatusBadRequest, "ventana inválida"},
		{"E3: fecha inválida", "fecha=2026-13-01", http.StatusBadRequest, "fecha inválida"},
		{"E4: fecha futura", "fecha=2030-01-01", http.StatusBadRequest, "fecha no puede ser posterior a hoy"},
		{"E5: sin parámetros", "", http.StatusBadRequest, "parámetros requeridos"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			rec := pedir(h, c.query)
			if rec.Code != c.codigo {
				t.Fatalf("código = %d, want %d", rec.Code, c.codigo)
			}
			if got := mensajeError(t, rec); got != c.mensaje {
				t.Errorf("mensaje = %q, want %q", got, c.mensaje)
			}
		})
	}
}

func TestHandlerPosicionesAPICaida(t *testing.T) {
	h, cerrar := handlerDePrueba(t, mockMLBCaido())
	defer cerrar()

	rec := pedir(h, "liga=AL&temporada=2026&fecha=2026-09-11&ventana=temporada")
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("código = %d, want 502", rec.Code)
	}
	if got := mensajeError(t, rec); got != "error al consultar la API" {
		t.Errorf("mensaje = %q", got)
	}
}

// --- Backtesting ---

func TestHandlerPosicionesBacktesting(t *testing.T) {
	h, cerrar := handlerDePrueba(t, mockMLB())
	defer cerrar()

	t.Run("B1: el partido de la fecha elegida no cuenta", func(t *testing.T) {
		rec := pedir(h, "liga=AL&temporada=2026&fecha=2026-09-11&ventana=temporada")
		respuesta := posicionesDe(t, rec)
		lider := buscarEquipo(t, respuesta.TablaGeneral, "E100")
		// El fixture tiene 6 partidos; con fecha 09-11 cuentan los 4 anteriores.
		if lider.Ganados != 4 {
			t.Errorf("Ganados = %d, want 4 (ni el partido del día ni los posteriores)", lider.Ganados)
		}
	})

	t.Run("B2: fecha 05-15 solo cuenta el partido del 05-01", func(t *testing.T) {
		rec := pedir(h, "liga=AL&temporada=2026&fecha=2026-05-15&ventana=temporada")
		respuesta := posicionesDe(t, rec)
		equipo := buscarEquipo(t, respuesta.TablaGeneral, "E101")
		if equipo.Ganados != 1 || equipo.Perdidos != 0 {
			t.Errorf("G-P = %d-%d, want 1-0", equipo.Ganados, equipo.Perdidos)
		}
	})

	t.Run("B3: la ventana de 7 días son los 7 días anteriores (09-04 a 09-10)", func(t *testing.T) {
		rec := pedir(h, "liga=AL&temporada=2026&fecha=2026-09-11&ventana=7")
		respuesta := posicionesDe(t, rec)
		equipo := buscarEquipo(t, respuesta.TablaGeneral, "E101")
		// Entran el 09-06 (local, gana) y el 09-09 (local, gana).
		if equipo.Ganados != 2 || equipo.Perdidos != 0 {
			t.Errorf("G-P = %d-%d, want 2-0", equipo.Ganados, equipo.Perdidos)
		}
	})
}

// --- Recálculo por ventana ---

func TestHandlerPosicionesVentana(t *testing.T) {
	h, cerrar := handlerDePrueba(t, mockMLB())
	defer cerrar()

	temporada := posicionesDe(t, pedir(h, "liga=AL&temporada=2026&fecha=2026-09-11&ventana=temporada"))
	siete := posicionesDe(t, pedir(h, "liga=AL&temporada=2026&fecha=2026-09-11&ventana=7"))
	tres := posicionesDe(t, pedir(h, "liga=AL&temporada=2026&fecha=2026-09-11&ventana=3"))

	t.Run("V1: G-P de 7 días difiere de temporada", func(t *testing.T) {
		a := buscarEquipo(t, temporada.TablaGeneral, "E101")
		b := buscarEquipo(t, siete.TablaGeneral, "E101")
		if a.Ganados == b.Ganados && a.Perdidos == b.Perdidos {
			t.Errorf("G-P no cambió al cambiar de ventana: %d-%d", a.Ganados, a.Perdidos)
		}
	})

	t.Run("V2: 3 días usa menos partidos que 7 días", func(t *testing.T) {
		b := buscarEquipo(t, siete.TablaGeneral, "E101")
		c := buscarEquipo(t, tres.TablaGeneral, "E101")
		juegosSiete := b.Ganados + b.Perdidos
		juegosTres := c.Ganados + c.Perdidos
		if juegosTres >= juegosSiete {
			t.Errorf("3 días = %d partidos, 7 días = %d", juegosTres, juegosSiete)
		}
	})

	t.Run("V3: PA se recalcula dentro de la ventana", func(t *testing.T) {
		paTemp := buscarEquipo(t, temporada.TablaGeneral, "E101").PA
		paSiete := buscarEquipo(t, siete.TablaGeneral, "E101").PA
		if paTemp == paSiete {
			t.Errorf("PA no cambió al cambiar de ventana: %q", paTemp)
		}
		if paTemp != "1.0" {
			t.Errorf("PA temporada = %q, want 1.0", paTemp)
		}
	})

	t.Run("V4: casa y visitante reflejan la ventana", func(t *testing.T) {
		c := buscarEquipo(t, tres.TablaGeneral, "E101")
		// En los últimos 3 días (09-08 a 09-10) solo entra el 09-09, en casa y ganado.
		if c.Casa != "1-0" || c.Vis != "0-0" {
			t.Errorf("Casa/Vis = %q/%q, want 1-0/0-0", c.Casa, c.Vis)
		}
	})

	t.Run("V5: racha usa partidos de la ventana", func(t *testing.T) {
		c := buscarEquipo(t, tres.TablaGeneral, "E101")
		if c.Racha != "G1" {
			t.Errorf("Racha = %q, want G1", c.Racha)
		}
	})

	t.Run("V6: equipo sin partidos muestra valores vacíos", func(t *testing.T) {
		equipo := buscarEquipo(t, siete.TablaGeneral, "E114")
		if equipo.Ganados != 0 || equipo.Perdidos != 0 {
			t.Errorf("G-P = %d-%d, want 0-0", equipo.Ganados, equipo.Perdidos)
		}
		if equipo.PCT != "—" || equipo.Racha != "—" {
			t.Errorf("PCT/Racha = %q/%q, want —/—", equipo.PCT, equipo.Racha)
		}
	})
}

// --- Ordenamiento ---

func TestHandlerPosicionesOrden(t *testing.T) {
	h, cerrar := handlerDePrueba(t, mockMLB())
	defer cerrar()

	respuesta := posicionesDe(t, pedir(h, "liga=AL&temporada=2026&fecha=2026-09-11&ventana=temporada"))

	t.Run("O1: tabla general ordenada por récord", func(t *testing.T) {
		for i := 1; i < len(respuesta.TablaGeneral); i++ {
			anterior := respuesta.TablaGeneral[i-1]
			actual := respuesta.TablaGeneral[i]
			if anterior.Ganados < actual.Ganados {
				t.Fatalf("desorden en la tabla general: %d ganados antes que %d", anterior.Ganados, actual.Ganados)
			}
		}
		if respuesta.TablaGeneral[0].Ganados != 4 {
			t.Errorf("el primero debería tener 4 ganados, got %d", respuesta.TablaGeneral[0].Ganados)
		}
	})

	t.Run("O2: cada división sigue el mismo criterio", func(t *testing.T) {
		for nombre, equipos := range map[string][]dto.EquipoPosicionDTO{
			"este": respuesta.Divisiones.Este, "central": respuesta.Divisiones.Central, "oeste": respuesta.Divisiones.Oeste,
		} {
			for i := 1; i < len(equipos); i++ {
				if equipos[i-1].Ganados < equipos[i].Ganados {
					t.Errorf("división %s desordenada en la posición %d", nombre, i)
				}
			}
		}
	})
}
