package negocio

import (
	"errors"
	"strings"
	"time"
)

var ErrMora = errors.New("factura vencida: se requiere autorización antes de vender")
var ErrCuota = errors.New("límite mensual de consultas agotado")

type Pago struct {
	Registro
	AgenciaID, FacturaID int
	Importe              int64
	Referencia, Fecha    string
}
type EstadoFactura struct {
	Factura
	Pendiente int64
	Vencida   bool
	Pagos     []Pago
}

func hoy() string { return time.Now().In(time.FixedZone("Ecuador", -5*3600)).Format(time.DateOnly) }
func (s *Servicio) estadoFactura(f Factura) EstadoFactura {
	v := EstadoFactura{Factura: f, Pendiente: f.Importe, Pagos: []Pago{}}
	for _, p := range s.r.Pagos.Listar() {
		if p.FacturaID == f.ID {
			v.Pendiente -= p.Importe
			v.Pagos = append(v.Pagos, p)
		}
	}
	v.Vencida = v.Pendiente > 0 && f.Vencimiento != "" && f.Vencimiento < hoy()
	return v
}
func (s *Servicio) Cartera(rol string, id int) ([]EstadoFactura, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !autorizado(rol) {
		return nil, ErrPermiso
	}
	if id < 1 || !s.agenciaValida(id) {
		return nil, ErrAusente
	}
	lista := []EstadoFactura{}
	for _, f := range s.r.Facturas.Listar() {
		if f.AgenciaID == id {
			lista = append(lista, s.estadoFactura(f))
		}
	}
	return lista, nil
}
func (s *Servicio) Pagar(rol string, p Pago) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !autorizado(rol) {
		return 0, ErrPermiso
	}
	f, e := s.r.Facturas.Obtener(p.FacturaID)
	if e != nil {
		return 0, ErrAusente
	}
	p.Referencia = strings.TrimSpace(p.Referencia)
	if p.Importe <= 0 || p.Referencia == "" || p.AgenciaID != 0 && p.AgenciaID != f.AgenciaID {
		return 0, ErrInvalido
	}
	for _, o := range s.r.Pagos.Listar() {
		if o.Referencia == p.Referencia {
			if o.FacturaID == p.FacturaID && o.Importe == p.Importe {
				return o.ID, nil
			}
			return 0, ErrConflicto
		}
	}
	if p.Importe > s.estadoFactura(f).Pendiente {
		return 0, ErrConflicto
	}
	p.AgenciaID = f.AgenciaID
	p.Fecha = hoy()
	if p.AgenciaID != 0 {
		a, e := s.r.Agencias.Obtener(p.AgenciaID)
		if e != nil {
			return 0, ErrAusente
		}
		a.Abonado += p.Importe
		if e = s.r.Agencias.Actualizar(a.ID, a); e != nil {
			return 0, e
		}
	}
	return s.r.Pagos.Crear(p), nil
}
func (s *Servicio) morosa(id int) bool {
	if id == 0 {
		return false
	}
	for _, f := range s.r.Facturas.Listar() {
		if f.AgenciaID == id && s.estadoFactura(f).Vencida {
			return true
		}
	}
	return false
}
func (s *Servicio) Autorizar(rol string, id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if rol != "propietario" {
		return ErrPermiso
	}
	if !s.morosa(id) {
		return ErrConflicto
	}
	if s.permisos == nil {
		s.permisos = map[int]bool{}
	}
	s.permisos[id] = true
	return nil
}

// Llamar bajo el mismo bloqueo que guarda la venta, tras las demás validaciones.
func (s *Servicio) validarCredito(id int) error {
	if s.morosa(id) && !s.permisos[id] {
		return ErrMora
	}
	delete(s.permisos, id)
	return nil
}

type consumo struct {
	mes string
	n   int
}

func (s *Servicio) Limites(agencias, externo int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.maxAgencias = agencias
	s.maxExterno = externo
}
func (s *Servicio) consumir(id, max int, mes string) error {
	if max <= 0 {
		return nil
	}
	if s.consumos == nil {
		s.consumos = map[int]consumo{}
	}
	c := s.consumos[id]
	if c.mes != mes {
		c = consumo{mes: mes}
	}
	if c.n >= max {
		return ErrCuota
	}
	c.n++
	s.consumos[id] = c
	return nil
}
