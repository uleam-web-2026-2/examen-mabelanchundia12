package transporte

import (
	"examen/internal/almacen"
	"examen/internal/negocio"
	"github.com/go-chi/chi/v5"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHosteriaHTTP(t *testing.T) {
	r := chi.NewRouter()
	Rutas(r, negocio.NuevoServicio(almacen.Hosteria()))
	probar := func(m, url, body string, code int, parte string) {
		t.Helper()
		w := httptest.NewRecorder()
		req := httptest.NewRequest(m, url, strings.NewReader(body))
		r.ServeHTTP(w, req)
		if w.Code != code || !strings.Contains(w.Body.String(), parte) {
			t.Fatalf("%s: %d %s", url, w.Code, w.Body.String())
		}
	}
	probar("POST", "/habitaciones", `{"Categoria":"doble"}`, 201, `"id":1`)
	probar("POST", "/huespedes", `{"Nombre":"Eva"}`, 201, `"id":1`)
	b := `{"HabitacionID":1,"HuespedID":1,"Entrada":"2026-06-01","Salida":"2026-06-02","Canal":"correo","TarifaPublica":10000,"Anticipo":5000}`
	probar("POST", "/reservas", b, 201, `"id":1`)
	probar("POST", "/reservas", b, 409, "ocupada")
	probar("PATCH", "/reservas/1/cancelada", "", 200, "cancelada")
	probar("GET", "/habitaciones?fecha=2026-06-01", "", 200, "libre")
	probar("POST", "/salidas", `{"Fecha":"2026-06-01","Guia":"Luis","Operadora":"propia"}`, 201, "id")
	probar("POST", "/pasajes", `{"SalidaID":1,"HuespedID":1,"TarifaPublica":3000,"Pagado":2000}`, 201, "id")
	probar("PATCH", "/salidas/1/zarpada", "", 422, "faltan")
	probar("PATCH", "/salidas/1/cancelada_mar", "", 200, "2000")
	probar("GET", "/informes/2026-06", "", 403, "error")
	probar("POST", "/reservas", "{}{}", 400, "error")
}
