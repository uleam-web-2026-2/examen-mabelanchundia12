// Package transporte atiende HTTP: lee la petición, llama al servicio y responde.
package transporte

import (
	"net/http"

	"examen/internal/respuesta"
)

// Salud responde que el servidor está encendido. Sirve para probar que arranca.
func Salud(w http.ResponseWriter, _ *http.Request) {
	respuesta.JSON(w, http.StatusOK, map[string]string{"estado": "ok"})
}
