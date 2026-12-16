package transporte

import (
	"encoding/json"
	"examen/internal/negocio"
	"examen/internal/respuesta"
	g "github.com/graphql-go/graphql"
	"net/http"
	"strings"
)

func consultas(s *negocio.Servicio, claves map[string]int) http.HandlerFunc {
	tipo := func(nombre string, campos string) *g.Object {
		f := g.Fields{}
		for _, k := range strings.Fields(campos) {
			t := g.String
			if k == "id" || k == "libres" || k == "salidaID" {
				t = g.Int
			}
			f[k] = &g.Field{Type: t}
		}
		return g.NewObject(g.ObjectConfig{Name: nombre, Fields: f})
	}
	reserva := tipo("Reserva", "id entrada salida estado")
	pasaje := tipo("Pasaje", "id salidaID estado")
	salida := tipo("Salida", "id fecha operadora estado libres")
	esquema, e := g.NewSchema(g.SchemaConfig{Query: g.NewObject(g.ObjectConfig{Name: "Query", Fields: g.Fields{
		"reservas":      &g.Field{Type: g.NewList(reserva)},
		"pasajes":       &g.Field{Type: g.NewList(pasaje)},
		"salidas":       &g.Field{Type: g.NewList(salida)},
		"saldoCentavos": &g.Field{Type: g.Float},
	}})})
	if e != nil {
		panic(e)
	}
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		id := claves[token]
		if !ok || token == "" || id < 1 {
			respuesta.Error(w, 401, "credencial de agencia requerida")
			return
		}
		var q struct {
			Query, OperationName string
			Variables            map[string]any
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384)).Decode(&q) != nil {
			respuesta.Error(w, 400, "JSON inválido")
			return
		}
		c, e := s.ConsultaAgencia(id)
		if e != nil {
			devolver(w, 200, nil, e)
			return
		}
		rs, ps, vs := []map[string]any{}, []map[string]any{}, []map[string]any{}
		for _, v := range c.Reservas {
			rs = append(rs, map[string]any{"id": v.ID, "entrada": v.Entrada, "salida": v.Salida, "estado": v.Estado})
		}
		for _, v := range c.Pasajes {
			ps = append(ps, map[string]any{"id": v.ID, "salidaID": v.SalidaID, "estado": v.Estado})
		}
		for _, v := range s.Cupos() {
			vs = append(vs, map[string]any{"id": v.ID, "fecha": v.Fecha, "operadora": v.Operadora, "estado": v.Estado, "libres": v.Libres})
		}
		root := map[string]any{"reservas": rs, "pasajes": ps, "salidas": vs, "saldoCentavos": c.Saldo}
		respuesta.JSON(w, 200, g.Do(g.Params{Schema: esquema, RequestString: q.Query, OperationName: q.OperationName, VariableValues: q.Variables, RootObject: root, Context: r.Context()}))
	}
}
