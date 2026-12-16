package negocio

import (
	"context"
	"errors"
	"strings"
	"time"
)

type Cupos struct {
	ID                       int
	Fecha, Operadora, Estado string
	Libres                   int
}

func (s *Servicio) Cupos() []Cupos {
	s.mu.Lock()
	defer s.mu.Unlock()
	ocupados := map[int]int{}
	for _, p := range s.r.Pasajes.Listar() {
		if p.Estado != Cancelada {
			ocupados[p.SalidaID]++
		}
	}
	lista := []Cupos{}
	for _, v := range s.r.Salidas.Listar() {
		c := Cupos{v.ID, v.Fecha, v.Operadora, v.Estado, 0}
		if v.Estado == Programada {
			c.Libres = v.Capacidad - ocupados[v.ID]
			if c.Libres == 0 {
				c.Estado = "completa"
			}
		}
		lista = append(lista, c)
	}
	return lista
}

type Cuenta struct {
	Reservas []Reserva
	Pasajes  []Pasaje
	Saldo    int64
}

func (s *Servicio) ConsultaAgencia(id int) (Cuenta, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, e := s.r.Agencias.Obtener(id)
	if e != nil {
		return Cuenta{}, ErrAusente
	}
	if e := s.consumir(id, s.maxAgencias, hoy()[:7]); e != nil {
		return Cuenta{}, e
	}
	c := Cuenta{[]Reserva{}, []Pasaje{}, -a.Abonado}
	for _, r := range s.r.Reservas.Listar() {
		if r.AgenciaID == id {
			c.Reservas = append(c.Reservas, r)
			if r.Estado == Confirmada {
				c.Saldo += Neta(r.TarifaPublica) - r.Anticipo
			}
		}
	}
	for _, p := range s.r.Pasajes.Listar() {
		if p.AgenciaID == id {
			c.Pasajes = append(c.Pasajes, p)
			if p.Estado != Cancelada {
				c.Saldo += Neta(p.TarifaPublica) - p.Pagado
			}
		}
	}
	return c, nil
}

type LectorHuesped interface {
	Buscar(context.Context, string) (Huesped, error)
}

var ErrExterno = errors.New("facturación temporalmente no disponible")

func (s *Servicio) Importar(ctx context.Context, l LectorHuesped, cedula string) (int, error) {
	cedula = strings.TrimSpace(cedula)
	if cedula == "" {
		return 0, ErrInvalido
	}
	s.mu.Lock()
	for _, h := range s.r.Huespedes.Listar() {
		if h.Cedula == cedula {
			s.mu.Unlock()
			return 0, ErrDuplicado
		}
	}
	if l != nil {
		if e := s.consumir(0, s.maxExterno, hoy()[:7]); e != nil {
			s.mu.Unlock()
			return 0, e
		}
	}
	s.mu.Unlock()
	if l == nil {
		return 0, ErrExterno
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	h, e := l.Buscar(ctx, cedula)
	if errors.Is(e, ErrAusente) {
		return 0, ErrAusente
	}
	if e != nil || h.Cedula != cedula {
		return 0, ErrExterno
	}
	h.ID = 0
	return s.Registrar(h)
}
