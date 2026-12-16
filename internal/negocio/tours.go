package negocio

import "strings"

func (s *Servicio) Programar(v Salida) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v.Operadora = strings.TrimSpace(v.Operadora)
	v.Guia = strings.TrimSpace(v.Guia)
	if !fecha(v.Fecha) || v.Guia == "" || v.Operadora == "" {
		return 0, ErrInvalido
	}
	if strings.EqualFold(v.Operadora, Propia) {
		v.Operadora = Propia
		v.Capacidad = 16
	}
	if v.Capacidad < 1 {
		return 0, ErrInvalido
	}
	v.Estado = Programada
	return s.r.Salidas.Crear(v), nil
}
func (s *Servicio) Vender(p Pasaje) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, e := s.r.Salidas.Obtener(p.SalidaID)
	if e != nil {
		return 0, ErrAusente
	}
	if v.Estado != Programada {
		return 0, ErrConflicto
	}
	if !s.agenciaValida(p.AgenciaID) || p.TarifaPublica <= 0 || p.Pagado < 0 || p.Pagado > precio(p.TarifaPublica, p.AgenciaID) {
		return 0, ErrInvalido
	}
	if p.HuespedID == 0 && p.AgenciaID == 0 {
		return 0, ErrInvalido
	}
	if p.HuespedID != 0 {
		if _, e := s.r.Huespedes.Obtener(p.HuespedID); e != nil {
			return 0, ErrAusente
		}
	}
	n := 0
	for _, o := range s.r.Pasajes.Listar() {
		if o.SalidaID == v.ID {
			if o.HuespedID != 0 && o.HuespedID == p.HuespedID {
				return 0, ErrDuplicado
			}
			n++
		}
	}
	if n >= v.Capacidad {
		return 0, ErrCupo
	}
	if e := s.validarCredito(p.AgenciaID); e != nil {
		return 0, e
	}
	p.Estado = Confirmada
	p.PorDevolver = 0
	return s.r.Pasajes.Crear(p), nil
}
func (s *Servicio) Identificar(id, h int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, e := s.r.Pasajes.Obtener(id)
	if e != nil {
		return ErrAusente
	}
	if p.HuespedID != 0 || p.Estado != Confirmada {
		return ErrConflicto
	}
	if _, e := s.r.Huespedes.Obtener(h); e != nil {
		return ErrAusente
	}
	for _, o := range s.r.Pasajes.Listar() {
		if o.SalidaID == p.SalidaID && o.HuespedID == h {
			return ErrDuplicado
		}
	}
	p.HuespedID = h
	return s.r.Pasajes.Actualizar(id, p)
}
func (s *Servicio) Manifestar(id int, guia string) ([]Huesped, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, e := s.r.Salidas.Obtener(id)
	if e != nil || v.Guia != guia {
		return nil, ErrAusente
	}
	lista := []Huesped{}
	for _, p := range s.r.Pasajes.Listar() {
		if p.SalidaID == id {
			h, _ := s.r.Huespedes.Obtener(p.HuespedID)
			lista = append(lista, h)
		}
	}
	return lista, nil
}
func (s *Servicio) CambiarSalida(id int, estado string) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, e := s.r.Salidas.Obtener(id)
	if e != nil {
		return 0, ErrAusente
	}
	if v.Estado != Programada || (estado != Zarpada && estado != "cancelada_mar" && estado != "cancelada_agencia") {
		return 0, ErrConflicto
	}
	var devolver int64
	for _, p := range s.r.Pasajes.Listar() {
		if p.SalidaID != id {
			continue
		}
		if estado == Zarpada {
			h, e := s.r.Huespedes.Obtener(p.HuespedID)
			if e != nil || h.Nombre == "" || h.Cedula == "" {
				return 0, ErrDocumento
			}
		} else {
			p.Estado = Cancelada
			if estado == "cancelada_mar" {
				p.PorDevolver = p.Pagado
			}
			devolver += p.Pagado
			if e := s.r.Pasajes.Actualizar(p.ID, p); e != nil {
				return 0, e
			}
		}
	}
	v.Estado = estado
	return devolver, s.r.Salidas.Actualizar(id, v)
}
func (s *Servicio) RegistrarFactura(f Factura) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if (f.ReservaID == 0) == (f.PasajeID == 0) || strings.TrimSpace(f.Pagador) == "" || strings.TrimSpace(f.Numero) == "" || f.Importe <= 0 {
		return 0, ErrInvalido
	}
	if f.ReservaID != 0 {
		if _, e := s.r.Reservas.Obtener(f.ReservaID); e != nil {
			return 0, ErrAusente
		}
	} else if _, e := s.r.Pasajes.Obtener(f.PasajeID); e != nil {
		return 0, ErrAusente
	}
	if f.Vencimiento != "" && !fecha(f.Vencimiento) {
		return 0, ErrInvalido
	}
	if f.AgenciaID != 0 {
		var origen int
		if f.ReservaID != 0 {
			r, _ := s.r.Reservas.Obtener(f.ReservaID)
			origen = r.AgenciaID
		} else {
			p, _ := s.r.Pasajes.Obtener(f.PasajeID)
			origen = p.AgenciaID
		}
		if origen != f.AgenciaID {
			return 0, ErrInvalido
		}
	}
	for _, o := range s.r.Facturas.Listar() {
		if o.Numero == f.Numero {
			return 0, ErrDuplicado
		}
	}
	return s.r.Facturas.Crear(f), nil
}
