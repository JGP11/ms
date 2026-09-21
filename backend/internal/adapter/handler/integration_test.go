//go:build integration

// Tests de integración de los endpoints contra la MLB Stats API real.
// Se ejecutan con: go test -tags integration ./internal/adapter/handler/...
package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/iosif/ms-backend/internal/adapter/dto"
	"github.com/iosif/ms-backend/internal/adapter/mlbapi"
	"github.com/iosif/ms-backend/internal/usecase"
)

func clienteReal() *mlbapi.Client {
	return mlbapi.NewClient(mlbapi.BaseURL)
}

func TestIntegracionEndpointPosiciones(t *testing.T) {
	cliente := clienteReal()
	h := NuevoPosicionesHandler(usecase.NuevoObtenerPosiciones(cliente, cliente))

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/posiciones?liga=AL&temporada=2025&fecha=2025-07-04&ventana=temporada",
		nil,
	)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("código = %d, want 200: %s", rec.Code, rec.Body.String())
	}

	var respuesta dto.PosicionesResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &respuesta); err != nil {
		t.Fatalf("JSON inválido: %v", err)
	}
	if len(respuesta.TablaGeneral) != 15 {
		t.Errorf("tabla general = %d, want 15", len(respuesta.TablaGeneral))
	}
	if len(respuesta.Divisiones.Este) != 5 || len(respuesta.Divisiones.Central) != 5 || len(respuesta.Divisiones.Oeste) != 5 {
		t.Errorf("divisiones = %d/%d/%d, want 5/5/5",
			len(respuesta.Divisiones.Este), len(respuesta.Divisiones.Central), len(respuesta.Divisiones.Oeste))
	}
	lider := respuesta.Divisiones.Este[0]
	if lider.PA != "—" && lider.PA != "0.0" {
		t.Errorf("PA del líder de la división Este = %q", lider.PA)
	}
	if lider.Casa == "" || lider.Vis == "" || lider.Racha == "" {
		t.Errorf("fila del líder incompleta: %+v", lider)
	}
}

func TestIntegracionEndpointPartidos(t *testing.T) {
	cliente := clienteReal()
	uc := usecase.NuevoObtenerPartidosDelDia(cliente, cliente, cliente)
	lista := NuevoPartidosDelDiaHandler(uc)
	detalle := NuevoDetallePartidoHandler(uc)

	req := httptest.NewRequest(http.MethodGet, "/api/partidos?fecha=2025-07-04&temporada=2025", nil)
	rec := httptest.NewRecorder()
	lista.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("código = %d, want 200: %s", rec.Code, rec.Body.String())
	}

	var respuesta dto.PartidosResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &respuesta); err != nil {
		t.Fatalf("JSON inválido: %v", err)
	}
	if len(respuesta.Partidos) == 0 {
		t.Fatal("esperaba partidos para la fecha")
	}

	for _, partido := range respuesta.Partidos {
		if partido.Local.Abreviatura == "" || partido.Visitante.Abreviatura == "" {
			t.Errorf("partido %d sin abreviatura de equipo", partido.ID)
		}
		if partido.Local.LogoURL == "" || partido.Visitante.LogoURL == "" {
			t.Errorf("partido %d sin logo de equipo", partido.ID)
		}
	}

	// El detalle del primer partido debe traer estadísticas de equipos y pitchers.
	primero := respuesta.Partidos[0]
	reqDetalle := httptest.NewRequest(
		http.MethodGet,
		"/api/partidos/"+strconv.Itoa(primero.ID)+"/detalle?fecha=2025-07-04&temporada=2025",
		nil,
	)
	reqDetalle.SetPathValue("id", strconv.Itoa(primero.ID))
	recDetalle := httptest.NewRecorder()
	detalle.ServeHTTP(recDetalle, reqDetalle)

	if recDetalle.Code != http.StatusOK {
		t.Fatalf("detalle: código = %d, want 200: %s", recDetalle.Code, recDetalle.Body.String())
	}
	var respuestaDetalle dto.DetallePartidoResponse
	if err := json.Unmarshal(recDetalle.Body.Bytes(), &respuestaDetalle); err != nil {
		t.Fatalf("detalle: JSON inválido: %v", err)
	}
	if respuestaDetalle.StatsLocal.Racha == "" || respuestaDetalle.StatsLocal.OPS == "" {
		t.Error("detalle sin estadísticas de equipo")
	}
	if respuestaDetalle.PitcherLocal == nil || respuestaDetalle.PitcherLocal.Nombre == "" {
		t.Error("detalle sin lanzador local")
	}
}
