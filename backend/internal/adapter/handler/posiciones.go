package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/iosif/ms-backend/internal/adapter/dto"
	"github.com/iosif/ms-backend/internal/domain"
	"github.com/iosif/ms-backend/internal/usecase"
)

const formatoFecha = "2006-01-02"

// PosicionesHandler sirve GET /api/posiciones.
type PosicionesHandler struct {
	uc    *usecase.ObtenerPosiciones
	ahora func() time.Time
}

// NuevoPosicionesHandler construye el handler con su caso de uso.
func NuevoPosicionesHandler(uc *usecase.ObtenerPosiciones) *PosicionesHandler {
	return &PosicionesHandler{uc: uc, ahora: time.Now}
}

func (h *PosicionesHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		errorJSON(w, http.StatusMethodNotAllowed, "método no permitido")
		return
	}

	consulta, err := parsearConsulta(r, h.ahora())
	if err != nil {
		errorJSON(w, http.StatusBadRequest, err.Error())
		return
	}

	posiciones, err := h.uc.Ejecutar(r.Context(), consulta.liga, consulta.temporada, consulta.fecha, consulta.ventana)
	if err != nil {
		errorDeConsulta(w, err)
		return
	}

	escribirJSON(w, http.StatusOK, dto.PosicionesDesdeDominio(posiciones))
}

type consultaPosiciones struct {
	liga      domain.Liga
	temporada int
	fecha     time.Time
	ventana   domain.VentanaTemporal
}

func parsearConsulta(r *http.Request, ahora time.Time) (consultaPosiciones, error) {
	q := r.URL.Query()

	liga, err := parsearLiga(q.Get("liga"))
	if err != nil {
		return consultaPosiciones{}, err
	}

	ventana, err := parsearVentana(q.Get("ventana"))
	if err != nil {
		return consultaPosiciones{}, err
	}

	fechaTexto := q.Get("fecha")
	if fechaTexto == "" {
		return consultaPosiciones{}, fmt.Errorf("parámetros requeridos")
	}
	fecha, err := time.ParseInLocation(formatoFecha, fechaTexto, time.UTC)
	if err != nil {
		return consultaPosiciones{}, fmt.Errorf("fecha inválida")
	}
	if fecha.After(ahora) {
		return consultaPosiciones{}, fmt.Errorf("fecha no puede ser posterior a hoy")
	}

	temporada, err := parsearTemporada(q.Get("temporada"), ahora)
	if err != nil {
		return consultaPosiciones{}, err
	}

	return consultaPosiciones{liga: liga, temporada: temporada, fecha: fecha, ventana: ventana}, nil
}

func parsearLiga(texto string) (domain.Liga, error) {
	switch texto {
	case "", string(domain.LigaAL):
		return domain.LigaAL, nil
	case string(domain.LigaNL):
		return domain.LigaNL, nil
	default:
		return "", fmt.Errorf("liga inválida")
	}
}

func parsearVentana(texto string) (domain.VentanaTemporal, error) {
	switch texto {
	case "", string(domain.VentanaTemporada):
		return domain.VentanaTemporada, nil
	case string(domain.Ventana7Dias):
		return domain.Ventana7Dias, nil
	case string(domain.Ventana5Dias):
		return domain.Ventana5Dias, nil
	case string(domain.Ventana3Dias):
		return domain.Ventana3Dias, nil
	default:
		return "", fmt.Errorf("ventana inválida")
	}
}

func parsearTemporada(texto string, ahora time.Time) (int, error) {
	if texto == "" {
		return ahora.Year(), nil
	}
	temporada, err := strconv.Atoi(texto)
	if err != nil {
		return 0, fmt.Errorf("temporada inválida")
	}
	return temporada, nil
}
