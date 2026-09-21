package handler

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/iosif/ms-backend/internal/adapter/dto"
	"github.com/iosif/ms-backend/internal/usecase"
)

// PartidosDelDiaHandler sirve GET /api/partidos: la lista compacta de la fecha.
type PartidosDelDiaHandler struct {
	uc    *usecase.ObtenerPartidosDelDia
	ahora func() time.Time
}

// NuevoPartidosDelDiaHandler construye el handler con su caso de uso.
func NuevoPartidosDelDiaHandler(uc *usecase.ObtenerPartidosDelDia) *PartidosDelDiaHandler {
	return &PartidosDelDiaHandler{uc: uc, ahora: time.Now}
}

func (h *PartidosDelDiaHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		errorJSON(w, http.StatusMethodNotAllowed, "método no permitido")
		return
	}

	consulta, err := parsearConsultaPartidos(r, h.ahora())
	if err != nil {
		errorJSON(w, http.StatusBadRequest, err.Error())
		return
	}

	partidos, err := h.uc.Ejecutar(r.Context(), consulta.temporada, consulta.fecha)
	if err != nil {
		errorDeConsulta(w, err)
		return
	}

	escribirJSON(w, http.StatusOK, dto.PartidosResumenDesdeDominio(partidos))
}

// DetallePartidoHandler sirve GET /api/partidos/{id}/detalle: las estadísticas de
// un partido, que se piden solo cuando el usuario abre la tarjeta.
type DetallePartidoHandler struct {
	uc    *usecase.ObtenerPartidosDelDia
	ahora func() time.Time
}

// NuevoDetallePartidoHandler construye el handler con su caso de uso.
func NuevoDetallePartidoHandler(uc *usecase.ObtenerPartidosDelDia) *DetallePartidoHandler {
	return &DetallePartidoHandler{uc: uc, ahora: time.Now}
}

func (h *DetallePartidoHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		errorJSON(w, http.StatusMethodNotAllowed, "método no permitido")
		return
	}

	partidoID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		errorJSON(w, http.StatusBadRequest, "identificador de partido inválido")
		return
	}

	consulta, err := parsearConsultaPartidos(r, h.ahora())
	if err != nil {
		errorJSON(w, http.StatusBadRequest, err.Error())
		return
	}

	detalle, err := h.uc.Detalle(r.Context(), consulta.temporada, consulta.fecha, partidoID)
	if errors.Is(err, usecase.ErrPartidoNoEncontrado) {
		errorJSON(w, http.StatusNotFound, "partido no encontrado")
		return
	}
	if err != nil {
		errorDeConsulta(w, err)
		return
	}

	escribirJSON(w, http.StatusOK, dto.DetallePartidoDesdeDominio(detalle))
}

type consultaPartidos struct {
	temporada int
	fecha     time.Time
}

func parsearConsultaPartidos(r *http.Request, ahora time.Time) (consultaPartidos, error) {
	q := r.URL.Query()

	fechaTexto := q.Get("fecha")
	if fechaTexto == "" {
		return consultaPartidos{}, fmt.Errorf("parámetros requeridos")
	}
	fecha, err := time.ParseInLocation(formatoFecha, fechaTexto, time.UTC)
	if err != nil {
		return consultaPartidos{}, fmt.Errorf("fecha inválida")
	}
	if fecha.After(ahora) {
		return consultaPartidos{}, fmt.Errorf("fecha no puede ser posterior a hoy")
	}

	temporada, err := parsearTemporada(q.Get("temporada"), ahora)
	if err != nil {
		return consultaPartidos{}, err
	}

	return consultaPartidos{temporada: temporada, fecha: fecha}, nil
}
