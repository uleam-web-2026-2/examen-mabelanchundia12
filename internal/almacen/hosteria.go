package almacen

import "examen/internal/negocio"

type tablaID[T any] struct{ *Tabla[T] }

func (t tablaID[T]) Crear(v T) int {
	id := t.Tabla.Crear(v)
	any(&v).(interface{ Asignar(int) }).Asignar(id)
	t.Tabla.Actualizar(id, v)
	return id
}
func nueva[T any]() tablaID[T] { return tablaID[T]{NuevaTabla[T]()} }
func Hosteria() negocio.Repositorios {
	return negocio.Repositorios{Pagos: nueva[negocio.Pago](),
		Habitaciones: nueva[negocio.Habitacion](), Huespedes: nueva[negocio.Huesped](),
		Agencias: nueva[negocio.Agencia](), Reservas: nueva[negocio.Reserva](),
		Salidas: nueva[negocio.Salida](), Pasajes: nueva[negocio.Pasaje](), Facturas: nueva[negocio.Factura](),
	}
}
