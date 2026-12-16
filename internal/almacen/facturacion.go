package almacen

import (
	"context"
	"database/sql"
	"examen/internal/negocio"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type Facturacion struct{ DB *sql.DB }

func (f Facturacion) Buscar(ctx context.Context, cedula string) (negocio.Huesped, error) {
	var h negocio.Huesped
	tx, e := f.DB.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if e != nil {
		return h, e
	}
	defer tx.Rollback()
	e = tx.QueryRowContext(ctx, "SELECT nombre, cedula FROM huespedes WHERE cedula = $1 LIMIT 1", cedula).Scan(&h.Nombre, &h.Cedula)
	if e == sql.ErrNoRows {
		return h, negocio.ErrAusente
	}
	return h, e
}
