package almacen

import (
	"errors"
	"sync"
	"testing"
)

type nota struct {
	ID    int
	Texto string
}

func TestTablaCreaListaActualizaYBorra(t *testing.T) {
	tabla := NuevaTabla[nota]()
	a := tabla.Crear(nota{Texto: "a"})
	b := tabla.Crear(nota{Texto: "b"})
	if a != 1 || b != 2 {
		t.Fatalf("ids %d %d", a, b)
	}
	if err := tabla.Actualizar(a, nota{ID: a, Texto: "a2"}); err != nil {
		t.Fatal(err)
	}
	if n, _ := tabla.Obtener(a); n.Texto != "a2" {
		t.Errorf("obtener: %+v", n)
	}
	if l := tabla.Listar(); len(l) != 2 || l[0].Texto != "a2" || l[1].Texto != "b" {
		t.Errorf("listar: %+v", l)
	}
	if err := tabla.Borrar(b); err != nil {
		t.Fatal(err)
	}
	if _, err := tabla.Obtener(b); !errors.Is(err, ErrNoExiste) {
		t.Errorf("borrado: %v", err)
	}
	if err := tabla.Actualizar(99, nota{}); !errors.Is(err, ErrNoExiste) {
		t.Errorf("actualizar inexistente: %v", err)
	}
}

func TestTablaAguantaPeticionesALaVez(t *testing.T) {
	tabla := NuevaTabla[nota]()
	var g sync.WaitGroup
	for range 100 {
		g.Go(func() { tabla.Crear(nota{}) })
	}
	g.Wait()
	if n := len(tabla.Listar()); n != 100 {
		t.Errorf("quedaron %d", n)
	}
}
