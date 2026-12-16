package negocio

import (
	"errors"
	"sync"
	"time"
)

var (
	ErrInvalido  = errors.New("datos inválidos")
	ErrAusente   = errors.New("registro inexistente")
	ErrConflicto = errors.New("operación incompatible con el estado actual")
	ErrCupo      = errors.New("capacidad agotada")
	ErrOcupada   = errors.New("habitación ocupada o bloqueada")
	ErrAnticipo  = errors.New("se requiere al menos el 50 % de anticipo")
	ErrDocumento = errors.New("faltan nombre y cédula para zarpar")
	ErrDuplicado = errors.New("cédula ya registrada")
)

const (
	Confirmada = "confirmada"
	Bloqueada  = "bloqueada"
	Cancelada  = "cancelada"
	NoShow     = "no_show"
	Propia     = "propia"
	Programada = "programada"
	Zarpada    = "zarpada"
)

type Registro struct {
	ID int `json:"id"`
}

func (r *Registro) Asignar(id int) { r.ID = id }

type Habitacion struct {
	Registro
	Categoria string
}
type Huesped struct {
	Registro
	Nombre, Cedula string
}
type Agencia struct {
	Registro
	Nombre  string
	Abonado int64
}
type Reserva struct {
	Registro
	HabitacionID, HuespedID, AgenciaID int
	Entrada, Salida, Canal, Estado     string
	TarifaPublica, Anticipo            int64
}
type Salida struct {
	Registro
	Fecha, Operadora, Guia, Estado string
	Capacidad                      int
}
type Pasaje struct {
	Registro
	SalidaID, HuespedID, AgenciaID     int
	TarifaPublica, Pagado, PorDevolver int64
	Estado                             string
}
type Factura struct {
	AgenciaID   int
	Vencimiento string
	Registro
	ReservaID, PasajeID int
	Pagador, Numero     string
	Importe             int64
}
type Repositorio[T any] interface {
	Crear(T) int
	Obtener(int) (T, error)
	Listar() []T
	Actualizar(int, T) error
}
type Repositorios struct {
	Pagos        Repositorio[Pago]
	Habitaciones Repositorio[Habitacion]
	Huespedes    Repositorio[Huesped]
	Agencias     Repositorio[Agencia]
	Reservas     Repositorio[Reserva]
	Salidas      Repositorio[Salida]
	Pasajes      Repositorio[Pasaje]
	Facturas     Repositorio[Factura]
}
type Servicio struct {
	permisos                map[int]bool
	consumos                map[int]consumo
	maxAgencias, maxExterno int
	mu                      sync.Mutex
	r                       Repositorios
}

func NuevoServicio(r Repositorios) *Servicio { return &Servicio{r: r} }
func fecha(f string) bool                    { _, err := time.Parse(time.DateOnly, f); return err == nil }
func Temporada(f string) (string, error) {
	d, e := time.Parse(time.DateOnly, f)
	if e != nil {
		return "", ErrInvalido
	}
	if d.Month() >= 6 && d.Month() <= 9 {
		return "alta", nil
	}
	return "baja", nil
}

// Los importes se representan en centavos. Redondeo al centavo más cercano.
func Neta(publica int64) int64 { return publica - (publica+2)/5 }
func precio(t int64, agencia int) int64 {
	if agencia != 0 {
		return Neta(t)
	}
	return t
}
func (s *Servicio) agenciaValida(id int) bool {
	if id == 0 {
		return true
	}
	_, e := s.r.Agencias.Obtener(id)
	return e == nil
}
