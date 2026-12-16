// Package almacen guarda los datos. Trae una tabla en memoria, ya hecha, para no
// instalar ni configurar una base durante el examen: los datos se pierden al
// apagar el servidor, y eso está bien aquí.
//
// Úsela dentro de sus propios repositorios, uno por entidad de su caso:
//
//	type Pedidos struct{ tabla *almacen.Tabla[negocio.Pedido] }
//
// y haga que cumplan la interfaz que declare su capa de negocio.
package almacen

import (
	"errors"
	"sort"
	"sync"
)

// ErrNoExiste: no hay un registro con ese id.
var ErrNoExiste = errors.New("no existe")

// Tabla guarda registros de tipo T por id. Se puede usar desde varias
// peticiones a la vez.
type Tabla[T any] struct {
	mu        sync.RWMutex
	registros map[int]T
	siguiente int
}

func NuevaTabla[T any]() *Tabla[T] {
	return &Tabla[T]{registros: map[int]T{}, siguiente: 1}
}

// Crear guarda el registro y devuelve el id que le tocó (1, 2, 3, …).
func (t *Tabla[T]) Crear(r T) int {
	t.mu.Lock()
	defer t.mu.Unlock()
	id := t.siguiente
	t.siguiente++
	t.registros[id] = r
	return id
}

func (t *Tabla[T]) Obtener(id int) (T, error) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	r, ok := t.registros[id]
	if !ok {
		return r, ErrNoExiste
	}
	return r, nil
}

// Listar devuelve los registros ordenados por id.
func (t *Tabla[T]) Listar() []T {
	t.mu.RLock()
	defer t.mu.RUnlock()
	ids := make([]int, 0, len(t.registros))
	for id := range t.registros {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	lista := make([]T, 0, len(ids))
	for _, id := range ids {
		lista = append(lista, t.registros[id])
	}
	return lista
}

func (t *Tabla[T]) Actualizar(id int, r T) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if _, ok := t.registros[id]; !ok {
		return ErrNoExiste
	}
	t.registros[id] = r
	return nil
}

func (t *Tabla[T]) Borrar(id int) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if _, ok := t.registros[id]; !ok {
		return ErrNoExiste
	}
	delete(t.registros, id)
	return nil
}
