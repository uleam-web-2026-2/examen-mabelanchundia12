// Package config lee los valores que cambian de máquina en máquina.
// El código no sabe cuánto valen: solo sabe cómo se llaman.
package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config es lo que el servidor necesita saber del entorno donde corre.
// Agregue aquí lo que su solución necesite (por ejemplo, DATABASE_URL).
type Config struct {
	Puerto       string        // cambia por máquina
	TiempoEspera time.Duration // cuánto se espera antes de cortar
}

// Cargar lee .env si existe, después las variables del sistema.
func Cargar() (Config, error) {
	// Si no hay .env no es un error: en un servidor real las variables ya vienen puestas.
	_ = godotenv.Load()

	var c Config
	c.Puerto = os.Getenv("PUERTO")
	if c.Puerto == "" {
		c.Puerto = "8080"
	}

	segundos := os.Getenv("TIEMPO_ESPERA_SEGUNDOS")
	if segundos == "" {
		segundos = "5"
	}
	n, err := strconv.Atoi(segundos)
	if err != nil || n <= 0 {
		return c, fmt.Errorf("TIEMPO_ESPERA_SEGUNDOS debe ser un entero mayor que cero, llegó %q", segundos)
	}
	c.TiempoEspera = time.Duration(n) * time.Second
	return c, nil
}
