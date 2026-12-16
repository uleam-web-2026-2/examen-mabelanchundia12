package transporte

import (
	"context"
	"examen/internal/almacen"
	"examen/internal/negocio"
	"github.com/coder/websocket"
	"github.com/go-chi/chi/v5"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type externo struct{}

func (externo) Buscar(ctx context.Context, c string) (negocio.Huesped, error) {
	if c == "error" {
		return negocio.Huesped{}, context.DeadlineExceeded
	}
	return negocio.Huesped{Nombre: "Test", Cedula: c}, nil
}
func TestReunion2(t *testing.T) {
	r := chi.NewRouter()
	s := negocio.NuevoServicio(almacen.Hosteria())
	Aplicacion(r, s, externo{}, map[string]int{"clave-prueba": 1}, 5*time.Second)
	pedir := func(m, u, b, token string, code int) string {
		t.Helper()
		w := httptest.NewRecorder()
		req := httptest.NewRequest(m, u, strings.NewReader(b))
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		r.ServeHTTP(w, req)
		if w.Code != code {
			t.Fatalf("%s %d %s", u, w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	post := func(u, b string) { t.Helper(); pedir("POST", u, b, "", 201) }
	t.Run("facturacion aislada", func(t *testing.T) {
		pedir("POST", "/importar", `{"Cedula":"error"}`, "", 503)
		post("/importar", `{"Cedula":"001"}`)
		pedir("POST", "/importar", `{"Cedula":"001"}`, "", 409)
	})
	post("/agencias", `{"Nombre":"una"}`)
	post("/agencias", `{"Nombre":"otra"}`)
	post("/salidas", `{"Fecha":"2026-08-09","Guia":"Sol","Operadora":"externa","Capacidad":2}`)
	srv := httptest.NewServer(r)
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	conectar := func(rol string) *websocket.Conn {
		c, _, e := websocket.Dial(ctx, "ws"+strings.TrimPrefix(srv.URL, "http")+"/ws?rol="+rol, nil)
		if e != nil {
			t.Fatal(e)
		}
		return c
	}
	leer := func(c *websocket.Conn) {
		_, m, e := c.Read(ctx)
		if e != nil || string(m) != "actualizar" {
			t.Fatalf("aviso %s %v", m, e)
		}
	}
	v := conectar("ventas")
	defer v.CloseNow()
	leer(v)
	g := conectar("recepcion")
	defer g.CloseNow()
	leer(g)
	post("/pasajes", `{"SalidaID":1,"AgenciaID":1,"TarifaPublica":1000}`)
	leer(v)
	leer(g)
	post("/pasajes", `{"SalidaID":1,"AgenciaID":2,"TarifaPublica":2000}`)
	leer(v)
	leer(g)
	q := `{"query":"{pasajes{id} saldoCentavos salidas{estado libres}}"}`
	pedir("POST", "/graphql", q, "", 401)
	resp := pedir("POST", "/graphql", q, "clave-prueba", 200)
	for _, f := range []string{`"pasajes":[{"id":1}]`, `"saldoCentavos":800`, `"estado":"completa"`, `"libres":0`} {
		if !strings.Contains(resp, f) {
			t.Fatal(resp)
		}
	}
	pedir("PATCH", "/salidas/1/cancelada_agencia", "", "", 200)
	leer(v)
	leer(g)
	if !strings.Contains(pedir("GET", "/salidas", "", "", 200), "cancelada_agencia") {
		t.Fatal("falta motivo")
	}
	pedir("POST", "/pasajes", `{"SalidaID":1,"AgenciaID":1,"TarifaPublica":1000}`, "", 409)
}
