package negocio

import (
	"errors"
	"strings"
	"time"
)

var ErrPermiso = errors.New("sin permiso")

type Venta struct {
	AgenciaID        int
	Nombre           string
	VentaNeta, Saldo int64
	Referidos        int
}
type Informe struct {
	NochesOcupadas, AgenciasConReferidos int
	Porcentaje                           float64
	Agencias                             []Venta
	PasajerosPorOperadora                map[string]int
}

func autorizado(rol string) bool { return rol == "propietario" || rol == "ventas" }
func (s *Servicio) Abonar(rol string, id int, monto int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !autorizado(rol) {
		return ErrPermiso
	}
	a, e := s.r.Agencias.Obtener(id)
	if e != nil {
		return ErrAusente
	}
	if monto <= 0 {
		return ErrInvalido
	}
	a.Abonado += monto
	return s.r.Agencias.Actualizar(id, a)
}
func (s *Servicio) Mensual(rol, mes string) (Informe, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var res Informe
	if !autorizado(rol) {
		return res, ErrPermiso
	}
	inicio, e := time.Parse("2006-01", mes)
	if e != nil {
		return res, ErrInvalido
	}
	fin := inicio.AddDate(0, 1, 0)
	res.PasajerosPorOperadora = map[string]int{}
	ventas := map[int]*Venta{}
	vistos := map[[2]int]bool{}
	for _, a := range s.r.Agencias.Listar() {
		ventas[a.ID] = &Venta{AgenciaID: a.ID, Nombre: a.Nombre, Saldo: -a.Abonado}
	}
	sumar := func(id, h int, f string, t, p int64) {
		if id == 0 {
			return
		}
		a := ventas[id]
		a.Saldo += Neta(t) - p
		if strings.HasPrefix(f, mes+"-") {
			a.VentaNeta += Neta(t)
			key := [2]int{id, h}
			if h != 0 && !vistos[key] {
				a.Referidos++
				vistos[key] = true
			}
		}
	}
	for _, r := range s.r.Reservas.Listar() {
		if r.Estado != Confirmada {
			continue
		}
		for d := inicio; d.Before(fin); d = d.AddDate(0, 0, 1) {
			f := d.Format(time.DateOnly)
			if r.Entrada <= f && f < r.Salida {
				res.NochesOcupadas++
			}
		}
		sumar(r.AgenciaID, r.HuespedID, r.Entrada, r.TarifaPublica, r.Anticipo)
	}
	res.Porcentaje = 100 * float64(res.NochesOcupadas) / (12 * fin.Sub(inicio).Hours() / 24)
	for _, p := range s.r.Pasajes.Listar() {
		if p.Estado == Cancelada {
			continue
		}
		v, _ := s.r.Salidas.Obtener(p.SalidaID)
		sumar(p.AgenciaID, p.HuespedID, v.Fecha, p.TarifaPublica, p.Pagado)
		if v.Estado == Zarpada && strings.HasPrefix(v.Fecha, mes+"-") {
			res.PasajerosPorOperadora[v.Operadora]++
		}
	}
	for _, a := range s.r.Agencias.Listar() {
		v := ventas[a.ID]
		res.Agencias = append(res.Agencias, *v)
		if v.Referidos > 0 {
			res.AgenciasConReferidos++
		}
	}
	return res, nil
}
