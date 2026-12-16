package transporte

import (
	"encoding/json"
	"errors"
	"examen/internal/negocio"
	"examen/internal/respuesta"
	"github.com/go-chi/chi/v5"
	"io"
	"net/http"
	"strconv"
)

func devolver(w http.ResponseWriter, estado int, dato any, e error) {
	if e == nil {
		respuesta.JSON(w, estado, dato)
		return
	}
	switch e {
	case negocio.ErrMora:
		estado = 409
	case negocio.ErrCuota:
		estado = 429
	case negocio.ErrAusente:
		estado = 404
	case negocio.ErrPermiso:
		estado = 403
	case negocio.ErrConflicto, negocio.ErrOcupada, negocio.ErrDuplicado, negocio.ErrCupo:
		estado = 409
	case negocio.ErrInvalido, negocio.ErrAnticipo, negocio.ErrDocumento:
		estado = 422
	default:
		respuesta.Error(w, 500, "error interno")
		return
	}
	respuesta.Error(w, estado, e.Error())
}
func entrada[T any](f func(T) (int, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var v *T
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536))
		d.DisallowUnknownFields()
		if d.Decode(&v) != nil || v == nil || !errors.Is(d.Decode(new(any)), io.EOF) {
			respuesta.Error(w, 400, "JSON inválido")
			return
		}
		id, e := f(*v)
		devolver(w, 201, map[string]int{"id": id}, e)
	}
}
func conID(f func(int, *http.Request) (any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, e := strconv.Atoi(chi.URLParam(r, "id"))
		if e != nil || id < 1 {
			respuesta.Error(w, 400, "id inválido")
			return
		}
		v, e := f(id, r)
		devolver(w, 200, v, e)
	}
}
func Rutas(r chi.Router, s *negocio.Servicio) {
	r.Post("/habitaciones", entrada(func(h negocio.Habitacion) (int, error) { return s.Habitacion(h.Categoria) }))
	r.Post("/huespedes", entrada(s.Registrar))
	r.Post("/agencias", entrada(func(a negocio.Agencia) (int, error) { return s.Agencia(a.Nombre) }))
	r.Post("/reservas", entrada(s.Reservar))
	r.Post("/salidas", entrada(s.Programar))
	r.Post("/pasajes", entrada(s.Vender))
	r.Post("/facturas", entrada(s.RegistrarFactura))
	r.Post("/pagos", func(w http.ResponseWriter, r *http.Request) {
		entrada(func(p negocio.Pago) (int, error) { return s.Pagar(r.Header.Get("X-Rol"), p) })(w, r)
	})
	r.Get("/agencias/{id}/facturas", conID(func(id int, r *http.Request) (any, error) { return s.Cartera(r.Header.Get("X-Rol"), id) }))
	r.Post("/agencias/{id}/autorizar", conID(func(id int, r *http.Request) (any, error) { return id, s.Autorizar(r.Header.Get("X-Rol"), id) }))
	r.Get("/habitaciones", func(w http.ResponseWriter, r *http.Request) {
		v, e := s.Disponibles(r.URL.Query().Get("fecha"))
		devolver(w, 200, v, e)
	})
	r.Get("/temporada", func(w http.ResponseWriter, r *http.Request) {
		v, e := negocio.Temporada(r.URL.Query().Get("fecha"))
		devolver(w, 200, v, e)
	})
	r.Patch("/reservas/{id}/{estado}", conID(func(id int, r *http.Request) (any, error) {
		estado := chi.URLParam(r, "estado")
		return estado, s.CambiarReserva(id, estado)
	}))
	r.Patch("/salidas/{id}/{estado}", conID(func(id int, r *http.Request) (any, error) {
		v, e := s.CambiarSalida(id, chi.URLParam(r, "estado"))
		return map[string]int64{"por_devolver": v}, e
	}))
	r.Patch("/pasajes/{id}/huesped/{h}", conID(func(id int, r *http.Request) (any, error) {
		h, _ := strconv.Atoi(chi.URLParam(r, "h"))
		return h, s.Identificar(id, h)
	}))
	r.Get("/salidas/{id}/pasajeros", conID(func(id int, r *http.Request) (any, error) { return s.Manifestar(id, r.Header.Get("X-Guia")) }))
	r.Get("/informes/{mes}", func(w http.ResponseWriter, r *http.Request) {
		v, e := s.Mensual(r.Header.Get("X-Rol"), chi.URLParam(r, "mes"))
		devolver(w, 200, v, e)
	})
	r.Post("/agencias/{id}/abonos", conID(func(id int, r *http.Request) (any, error) {
		m, _ := strconv.ParseInt(r.URL.Query().Get("centavos"), 10, 64)
		return id, s.Abonar(r.Header.Get("X-Rol"), id, m)
	}))
}
