package negocio_test

import (
	"examen/internal/almacen"
	. "examen/internal/negocio"
	"sync"
	"sync/atomic"
	"testing"
)

func nuevo() *Servicio { return NuevoServicio(almacen.Hosteria()) }
func igual[T comparable](t *testing.T, a, b T) {
	t.Helper()
	if a != b {
		t.Fatalf("resultado %v, esperaba %v", a, b)
	}
}
func ok(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func base(t *testing.T) (*Servicio, Reserva) {
	s := nuevo()
	h, e := s.Habitacion("doble")
	ok(t, e)
	p, e := s.Registrar(Huesped{Nombre: "Ana"})
	ok(t, e)
	return s, Reserva{HabitacionID: h, HuespedID: p, Canal: "Booking", Entrada: "2026-06-01", Salida: "2026-06-04", TarifaPublica: 10000, Anticipo: 5000}
}
func TestDoceHabitaciones(t *testing.T) {
	s := nuevo()
	for range 12 {
		_, e := s.Habitacion("familiar")
		ok(t, e)
	}
	_, e := s.Habitacion("doble")
	igual(t, e, ErrCupo)
}
func TestTemporadas(t *testing.T) {
	for d, v := range map[string]string{"2026-05-31": "baja", "2026-06-01": "alta", "2026-09-30": "alta", "2026-10-01": "baja"} {
		a, e := Temporada(d)
		ok(t, e)
		igual(t, a, v)
	}
}
func TestAnticipoMitad(t *testing.T) {
	s, r := base(t)
	r.Anticipo--
	_, e := s.Reservar(r)
	igual(t, e, ErrAnticipo)
	r.Anticipo++
	_, e = s.Reservar(r)
	ok(t, e)
}
func TestSolapamientoEntreCanalesYSalidaLibre(t *testing.T) {
	s, r := base(t)
	_, e := s.Reservar(r)
	ok(t, e)
	r.Canal = "mostrador"
	r.Entrada = "2026-06-03"
	r.Salida = "2026-06-06"
	_, e = s.Reservar(r)
	igual(t, e, ErrOcupada)
	r.Entrada = "2026-06-04"
	_, e = s.Reservar(r)
	ok(t, e)
}
func TestSoloUnaReservaSimultanea(t *testing.T) {
	s, r := base(t)
	var n atomic.Int32
	var g sync.WaitGroup
	for range 20 {
		g.Go(func() {
			if _, e := s.Reservar(r); e == nil {
				n.Add(1)
			}
		})
	}
	g.Wait()
	igual(t, n.Load(), int32(1))
}
func TestCancelarLiberaYNoShowSeConserva(t *testing.T) {
	s, r := base(t)
	id, e := s.Reservar(r)
	ok(t, e)
	ok(t, s.CambiarReserva(id, Cancelada))
	id, e = s.Reservar(r)
	ok(t, e)
	ok(t, s.CambiarReserva(id, NoShow))
	d, e := s.Disponibles(r.Entrada)
	ok(t, e)
	igual(t, d[0].Estado, NoShow)
}
func TestBloqueoAgenciaSinNombreYConfirmacion(t *testing.T) {
	s, r := base(t)
	b := r
	b.AgenciaID, _ = s.Agencia("Costa")
	b.Estado = Bloqueada
	b.Anticipo = 0
	b.HuespedID = 0
	id, e := s.Reservar(b)
	ok(t, e)
	_, e = s.Reservar(r)
	igual(t, e, ErrOcupada)
	r.ID = id
	r.AgenciaID = b.AgenciaID
	_, e = s.Reservar(r)
	ok(t, e)
}
func TestCedulaUnicaPermitePrerregistro(t *testing.T) {
	s, _ := base(t)
	_, e := s.Registrar(Huesped{Nombre: "B"})
	ok(t, e)
	h := Huesped{Nombre: "C", Cedula: "001"}
	_, e = s.Registrar(h)
	ok(t, e)
	h.Nombre = "Otro"
	_, e = s.Registrar(h)
	igual(t, e, ErrDuplicado)
}
func tour(t *testing.T) (*Servicio, Pasaje) {
	s := nuevo()
	v, e := s.Programar(Salida{Operadora: Propia, Guia: "Luz", Fecha: "2026-06-05", Capacidad: 99})
	ok(t, e)
	p, e := s.Registrar(Huesped{Nombre: "Eva"})
	ok(t, e)
	return s, Pasaje{SalidaID: v, HuespedID: p, TarifaPublica: 2500, Pagado: 2500}
}
func TestExternoSinAlojamientoDocumentoAntesDeZarpar(t *testing.T) {
	s, p := tour(t)
	_, e := s.Vender(p)
	ok(t, e)
	_, e = s.CambiarSalida(p.SalidaID, Zarpada)
	igual(t, e, ErrDocumento)
	_, e = s.Registrar(Huesped{Registro: Registro{ID: p.HuespedID}, Nombre: "Eva", Cedula: "001"})
	ok(t, e)
	_, e = s.CambiarSalida(p.SalidaID, Zarpada)
	ok(t, e)
	_, e = s.Vender(p)
	igual(t, e, ErrConflicto)
}
func TestGuiaSoloSuLista(t *testing.T) {
	s, p := tour(t)
	_, e := s.Vender(p)
	ok(t, e)
	_, e = s.Manifestar(p.SalidaID, "Otro")
	igual(t, e, ErrAusente)
	l, e := s.Manifestar(p.SalidaID, "Luz")
	ok(t, e)
	igual(t, l[0].Nombre, "Eva")
}
func TestAgenciaOcupaCuposYExternaSeparada(t *testing.T) {
	s, p := tour(t)
	a, _ := s.Agencia("Sol")
	b := Pasaje{SalidaID: p.SalidaID, AgenciaID: a, TarifaPublica: 1000}
	for range 16 {
		_, e := s.Vender(b)
		ok(t, e)
	}
	_, e := s.Vender(p)
	igual(t, e, ErrCupo)
	_, e = s.CambiarSalida(p.SalidaID, Zarpada)
	igual(t, e, ErrDocumento)
	p.SalidaID, e = s.Programar(Salida{Operadora: "Mar", Guia: "Luis", Capacidad: 1, Fecha: "2026-06-05"})
	ok(t, e)
	_, e = s.Vender(p)
	ok(t, e)
	b.SalidaID = p.SalidaID
	_, e = s.Vender(b)
	igual(t, e, ErrCupo)
}
func TestMalMarDevolucionSinDuplicar(t *testing.T) {
	s, p := tour(t)
	_, e := s.Vender(p)
	ok(t, e)
	m, e := s.CambiarSalida(p.SalidaID, "cancelada_mar")
	ok(t, e)
	igual(t, m, p.Pagado)
	_, e = s.CambiarSalida(p.SalidaID, "cancelada_mar")
	igual(t, e, ErrConflicto)
}
func TestTarifaCarteraOcupacionYReferidos(t *testing.T) {
	s, r := base(t)
	r.AgenciaID, _ = s.Agencia("Sol")
	r.Anticipo = 4000
	_, e := s.Reservar(r)
	ok(t, e)
	ok(t, s.Abonar("ventas", r.AgenciaID, 1000))
	i, e := s.Mensual("propietario", "2026-06")
	ok(t, e)
	igual(t, i.NochesOcupadas, 3)
	igual(t, i.AgenciasConReferidos, 1)
	igual(t, i.Agencias[0].VentaNeta, int64(8000))
	igual(t, i.Agencias[0].Saldo, int64(3000))
}
func TestRecepcionSinCartera(t *testing.T) {
	_, e := nuevo().Mensual("recepcion", "2026-06")
	igual(t, e, ErrPermiso)
}
func TestVariasFacturasPorPagador(t *testing.T) {
	s, r := base(t)
	id, e := s.Reservar(r)
	ok(t, e)
	f := Factura{Numero: "A", ReservaID: id, Pagador: "Agencia", Importe: 5000}
	_, e = s.RegistrarFactura(f)
	ok(t, e)
	f.Numero = "B"
	_, e = s.RegistrarFactura(f)
	ok(t, e)
	f.Pagador = ""
	_, e = s.RegistrarFactura(f)
	igual(t, e, ErrInvalido)
}
