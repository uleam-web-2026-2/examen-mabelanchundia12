package negocio_test

import (
	"context"
	. "examen/internal/negocio"
	"testing"
	"time"
)

func deuda(t *testing.T) (*Servicio, Reserva, int) {
	s, r := base(t)
	a, e := s.Agencia("Sol")
	ok(t, e)
	r.AgenciaID = a
	id, e := s.Reservar(r)
	ok(t, e)
	f, e := s.RegistrarFactura(Factura{AgenciaID: a, ReservaID: id, Numero: "001", Pagador: "Sol", Importe: 3000, Vencimiento: "2020-01-01"})
	ok(t, e)
	r.Entrada = "2026-07-01"
	r.Salida = "2026-07-02"
	return s, r, f
}
func TestPagoParcialIdempotenteYCancelacionDeDeuda(t *testing.T) {
	s, r, f := deuda(t)
	p := Pago{FacturaID: f, Importe: 1000, Referencia: "transferencia-1"}
	_, e := s.Pagar("recepcion", p)
	igual(t, e, ErrPermiso)
	id, e := s.Pagar("ventas", p)
	ok(t, e)
	otro, e := s.Pagar("ventas", p)
	ok(t, e)
	igual(t, id, otro)
	lista, e := s.Cartera("ventas", r.AgenciaID)
	ok(t, e)
	igual(t, len(lista[0].Pagos), 1)
	igual(t, lista[0].Pendiente, int64(2000))
	igual(t, lista[0].Vencida, true)
	_, e = s.Reservar(r)
	igual(t, e, ErrMora)
	p.Importe = 2001
	p.Referencia = "2"
	_, e = s.Pagar("ventas", p)
	igual(t, e, ErrConflicto)
	p.Importe = 2000
	_, e = s.Pagar("ventas", p)
	ok(t, e)
	_, e = s.Reservar(r)
	ok(t, e)
}
func TestSinAutorizacionNoGuardaNiConsumeCupo(t *testing.T) {
	s, r, _ := deuda(t)
	_, e := s.Reservar(r)
	igual(t, e, ErrMora)
	ds, e := s.Disponibles(r.Entrada)
	ok(t, e)
	igual(t, ds[0].Estado, "libre")
	v, e := s.Programar(Salida{Operadora: Propia, Fecha: r.Entrada, Guia: "Luz"})
	ok(t, e)
	p := Pasaje{SalidaID: v, AgenciaID: r.AgenciaID, TarifaPublica: 500}
	_, e = s.Vender(p)
	igual(t, e, ErrMora)
	igual(t, s.Cupos()[0].Libres, 16)
	igual(t, s.Autorizar("ventas", r.AgenciaID), ErrPermiso)
	ok(t, s.Autorizar("propietario", r.AgenciaID))
	_, e = s.Vender(p)
	ok(t, e)
	_, e = s.Vender(p)
	igual(t, e, ErrMora)
	igual(t, s.Cupos()[0].Libres, 15)
}

type proveedor struct{ n int }

func (p *proveedor) Buscar(ctx context.Context, c string) (Huesped, error) {
	p.n++
	if c == "lento" {
		select {
		case <-ctx.Done():
			return Huesped{}, ctx.Err()
		case <-time.After(5 * time.Second):
			return Huesped{}, nil
		}
	}
	return Huesped{Nombre: "Eva", Cedula: c}, nil
}
func TestCosteYTiempoProveedor(t *testing.T) {
	s := nuevo()
	s.Limites(1, 2)
	p := &proveedor{}
	ctx := context.Background()
	_, e := s.Importar(ctx, p, "123")
	ok(t, e)
	_, e = s.Importar(ctx, p, "123")
	igual(t, e, ErrDuplicado)
	inicio := time.Now()
	_, e = s.Importar(ctx, p, "lento")
	igual(t, e, ErrExterno)
	if time.Since(inicio) > 4*time.Second {
		t.Fatal("no se respetó el timeout")
	}
	_, e = s.Importar(ctx, p, "456")
	igual(t, e, ErrCuota)
	igual(t, p.n, 2)
}
func TestCuotaPorAgencia(t *testing.T) {
	s := nuevo()
	s.Limites(1, 1)
	a, _ := s.Agencia("A")
	b, _ := s.Agencia("B")
	_, e := s.ConsultaAgencia(a)
	ok(t, e)
	_, e = s.ConsultaAgencia(a)
	igual(t, e, ErrCuota)
	_, e = s.ConsultaAgencia(b)
	ok(t, e)
}
