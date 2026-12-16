# Examen práctico · Servidor

Este repositorio es su examen. Empieza casi vacío: un servidor que arranca y responde en `/salud`. Todo lo demás lo
decide usted a partir de lo que le cuente el cliente en cada reunión.

## Cómo arrancarlo

```bash
cp .env.example .env
go run .
# en otra terminal:
curl localhost:8080/salud
```

Pruebas: `go test ./...`

## Qué hay

| Archivo | Para qué |
| --- | --- |
| `main.go` | Lee la configuración, arma las rutas y enciende el servidor. Aquí conecta sus capas. |
| `internal/config` | Las variables de entorno. Agregue las que necesite (y póngalas en `.env.example`, nunca en `.env`). |
| `internal/respuesta` | La forma de cuerpo del curso: los datos en éxito y `{"error": "..."}` en fallo. |
| `internal/negocio` | Vacío: aquí van sus entidades, reglas y el servicio. |
| `internal/almacen` | `Tabla[T]`: una tabla en memoria ya hecha, para no instalar una base. Úsela dentro de sus repositorios. |
| `internal/transporte` | Los manejadores HTTP. Hoy solo `Salud`. |
| `docs/decisiones.md` | Lo que decidió en cada reunión y por qué. Se califica. |

El contenido del negocio y los repositorios de cada entidad los escribe usted, con los nombres de su caso.

## Cómo se entrega cada reunión

1. Escuche la reunión y entregue el formulario en el simulador.
2. Programe lo de esa reunión. Haga commits pequeños, con mensajes que digan qué hizo.
3. Haga `git push` a la rama principal.
4. En el simulador pulse **«Terminé de programar la reunión N»**. Le mostrará su último push: si es el suyo, confírmelo.

Cuenta lo que haya subido **antes** de pulsar el botón. Lo que suba después cuenta para la reunión siguiente.
