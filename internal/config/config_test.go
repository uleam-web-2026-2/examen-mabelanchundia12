package config

import (
	"testing"
	"time"
)

func TestCargarUsaLosValoresPorDefecto(t *testing.T) {
	t.Setenv("PUERTO", "")
	t.Setenv("TIEMPO_ESPERA_SEGUNDOS", "")
	c, err := Cargar()
	if err != nil {
		t.Fatal(err)
	}
	if c.Puerto != "8080" || c.TiempoEspera != 5*time.Second {
		t.Errorf("llegó %+v", c)
	}
}

func TestCargarRechazaUnTiempoQueNoEsNumero(t *testing.T) {
	t.Setenv("TIEMPO_ESPERA_SEGUNDOS", "cinco")
	if _, err := Cargar(); err == nil {
		t.Error("debía fallar")
	}
}
