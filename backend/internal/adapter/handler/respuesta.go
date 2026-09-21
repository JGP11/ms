package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

// escribirJSON serializa el cuerpo con el código HTTP indicado.
func escribirJSON(w http.ResponseWriter, codigo int, cuerpo any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(codigo)
	if err := json.NewEncoder(w).Encode(cuerpo); err != nil {
		log.Printf("error al codificar respuesta: %v", err)
	}
}

// errorJSON devuelve un error en formato JSON.
func errorJSON(w http.ResponseWriter, codigo int, mensaje string) {
	escribirJSON(w, codigo, map[string]string{"error": mensaje})
}

// errorDeConsulta informa del fallo de una consulta a la API externa. Si la petición
// agotó su plazo, se dice así en lugar de culpar a la API.
func errorDeConsulta(w http.ResponseWriter, err error) {
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		errorJSON(w, http.StatusGatewayTimeout, "la consulta tardó demasiado")
		return
	}
	errorJSON(w, http.StatusBadGateway, "error al consultar la API")
}
