package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"examen/internal/almacen"
	"examen/internal/config"
	"examen/internal/negocio"
	"examen/internal/transporte"
)

func main() {
	// 1. Leer el entorno. Si falta algo, se detiene aquí, con un mensaje claro.
	cfg, err := config.Cargar()
	if err != nil {
		log.Fatal("configuración: ", err)
	}

	// 2. Rutas. Arme aquí sus capas, de abajo hacia arriba: almacén → servicio → transporte.
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/salud", transporte.Salud)
	var lector negocio.LectorHuesped
	if dsn := os.Getenv("FACTURACION_DSN"); dsn != "" {
		db, e := sql.Open("pgx", dsn)
		if e == nil {
			db.SetMaxOpenConns(2)
			defer db.Close()
			lector = almacen.Facturacion{DB: db}
		} else {
			log.Print("facturación no disponible")
		}
	}
	claves := map[string]int{}
	if raw := os.Getenv("AGENCIAS_JSON"); raw != "" {
		if json.Unmarshal([]byte(raw), &claves) != nil {
			log.Print("credenciales de agencias inválidas")
			claves = nil
		}
	}
	servicio := negocio.NuevoServicio(almacen.Hosteria())
	limite := func(nombre string) int {
		v := os.Getenv(nombre)
		if v == "" {
			return 1000
		}
		n, e := strconv.Atoi(v)
		if e != nil || n < 1 {
			log.Fatal("límite inválido: ", nombre)
		}
		return n
	}
	servicio.Limites(limite("CONSULTAS_MES_AGENCIA"), limite("CONSULTAS_MES_PROVEEDOR"))
	transporte.Aplicacion(r, servicio, lector, claves, cfg.TiempoEspera)

	// 3. Servidor.
	servidor := &http.Server{
		Addr:         ":" + cfg.Puerto,
		Handler:      r,
		ReadTimeout:  cfg.TiempoEspera,
		WriteTimeout: cfg.TiempoEspera,
	}
	log.Println("escuchando en el puerto", cfg.Puerto)
	log.Fatal(servidor.ListenAndServe())
}
