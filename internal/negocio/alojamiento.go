package negocio

import "strings"

func (s *Servicio) Habitacion(categoria string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if strings.TrimSpace(categoria) == "" {
		return 0, ErrInvalido
	}
	if len(s.r.Habitaciones.Listar()) >= 12 {
		return 0, ErrCupo
	}
	return s.r.Habitaciones.Crear(Habitacion{Categoria: categoria}), nil
}
func (s *Servicio) Agencia(nombre string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if strings.TrimSpace(nombre) == "" {
		return 0, ErrInvalido
	}
	return s.r.Agencias.Crear(Agencia{Nombre: nombre}), nil
}
func (s *Servicio) Registrar(h Huesped) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	h.Nombre = strings.TrimSpace(h.Nombre)
	h.Cedula = strings.TrimSpace(h.Cedula)
	if h.Nombre == "" {
		return 0, ErrInvalido
	}
	if h.Cedula != "" {
		for _, otro := range s.r.Huespedes.Listar() {
			if otro.Cedula == h.Cedula && otro.ID != h.ID {
				return 0, ErrDuplicado
			}
		}
	}
	if h.ID != 0 {
		viejo, e := s.r.Huespedes.Obtener(h.ID)
		if e != nil {
			return 0, ErrAusente
		}
		if viejo.Cedula != "" && viejo.Cedula != h.Cedula {
			return 0, ErrConflicto
		}
		return h.ID, s.r.Huespedes.Actualizar(h.ID, h)
	}
	return s.r.Huespedes.Crear(h), nil
}
func ocupa(r Reserva) bool {
	return r.Estado == Confirmada || r.Estado == Bloqueada || r.Estado == NoShow
}
func (s *Servicio) Reservar(r Reserva) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !fecha(r.Entrada) || !fecha(r.Salida) || r.Entrada >= r.Salida || strings.TrimSpace(r.Canal) == "" || !s.agenciaValida(r.AgenciaID) {
		return 0, ErrInvalido
	}
	if _, e := s.r.Habitaciones.Obtener(r.HabitacionID); e != nil {
		return 0, ErrAusente
	}
	if r.ID != 0 {
		b, e := s.r.Reservas.Obtener(r.ID)
		if e != nil {
			return 0, ErrAusente
		}
		if b.Estado != Bloqueada || r.AgenciaID != b.AgenciaID || r.HabitacionID != b.HabitacionID || r.Entrada != b.Entrada || r.Salida != b.Salida {
			return 0, ErrConflicto
		}
	}
	for _, o := range s.r.Reservas.Listar() {
		if o.ID != r.ID && o.HabitacionID == r.HabitacionID && ocupa(o) && r.Entrada < o.Salida && o.Entrada < r.Salida {
			return 0, ErrOcupada
		}
	}
	if r.Estado == Bloqueada {
		if r.ID != 0 || r.AgenciaID == 0 || r.Anticipo != 0 || r.HuespedID != 0 {
			return 0, ErrInvalido
		}
	} else {
		if r.Estado != "" && r.Estado != Confirmada {
			return 0, ErrInvalido
		}
		if _, e := s.r.Huespedes.Obtener(r.HuespedID); e != nil {
			return 0, ErrAusente
		}
		t := precio(r.TarifaPublica, r.AgenciaID)
		if t <= 0 || r.Anticipo > t {
			return 0, ErrInvalido
		}
		if r.Anticipo < t/2+t%2 {
			return 0, ErrAnticipo
		}
		if e := s.validarCredito(r.AgenciaID); e != nil {
			return 0, e
		}
		r.Estado = Confirmada
	}
	if r.ID != 0 {
		return r.ID, s.r.Reservas.Actualizar(r.ID, r)
	}
	return s.r.Reservas.Crear(r), nil
}
func (s *Servicio) CambiarReserva(id int, estado string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, e := s.r.Reservas.Obtener(id)
	if e != nil {
		return ErrAusente
	}
	if !(r.Estado == Confirmada && (estado == Cancelada || estado == NoShow) || r.Estado == Bloqueada && estado == Cancelada) {
		return ErrConflicto
	}
	r.Estado = estado
	return s.r.Reservas.Actualizar(id, r)
}

type Disponibilidad struct {
	Habitacion
	Estado string
}

func (s *Servicio) Disponibles(dia string) ([]Disponibilidad, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !fecha(dia) {
		return nil, ErrInvalido
	}
	lista := []Disponibilidad{}
	for _, h := range s.r.Habitaciones.Listar() {
		estado := "libre"
		for _, r := range s.r.Reservas.Listar() {
			if ocupa(r) && r.HabitacionID == h.ID && r.Entrada <= dia && dia < r.Salida {
				estado = r.Estado
			}
		}
		lista = append(lista, Disponibilidad{h, estado})
	}
	return lista, nil
}
