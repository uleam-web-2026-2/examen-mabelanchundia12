# Decisiones

## Reunión 1

Fuentes de la entrevista en la Hostería Punta Jorobada. Las cifras monetarias son centavos y la tarifa pública corresponde al total del servicio. No se inventaron precios por categoría.

- Don Ramiro (inventario y temporadas) y Gaby (categorías y sobreventa). Hasta 12 habitaciones registradas, categoría textual y disponibilidad por noche para todos los canales. Alta entre junio y septiembre. Se verifica y guarda dentro de una sección crítica para evitar vender dos veces. Se excluye el día de salida como supuesto operativo.
- Don Ramiro (anticipos). Para confirmar se pide al menos la mitad del importe aplicable, redondeada hacia arriba al centavo. Se descarta confirmar sin anticipo. No se indicó excepción para agencias o Booking.
- Jairo (bloqueos). Una agencia puede apartar sin nombre, después confirmar el mismo intervalo o liberarlo. Sin vencimiento automático hasta recibir una duración.
- Gaby (cancelación e inasistencia) y Jairo (devoluciones variables). Cancelar libera la habitación; no-show conserva el registro sin decidir el destino del anticipo. Se conserva el intervalo reservado provisionalmente. No se inventa penalización.
- Gaby (lista del muelle y pasajeros externos) y Fabricio (prerregistro y duplicados). Se acepta persona sin cédula al registrar, pero no para zarpar. Se exige unicidad cuando existe documento. Un pasaje no exige alojamiento.
- Jairo (16 plazas y nombres tardíos) y Gaby (otras operadoras). Los cupos de agencias cuentan desde la venta incluso sin nombres. Cada salida tiene operadora y guía; la capacidad externa es explícita. No se suman plazas ajenas a las propias.
- Don Ramiro (mar adverso) frente a Gaby (ofrecer otra fecha). Se cancela y registra lo efectivamente pagado como importe por devolver, una sola vez. Se prioriza la instrucción del propietario; no se impone una nueva fecha ni se ejecuta una transferencia.
- Jairo (tarifa y cartera). Neto del 80 % redondeado al centavo. Se asume que aplica a los dos servicios vendidos por agencia. Saldo acumulado de operaciones vigentes menos anticipos, pagos y abonos. No se presume liquidación automática al cierre.
- Fabricio (facturación). Se registran referencias de facturas del proveedor existente por servicio y pagador. Varias facturas pueden referirse a la misma reserva. No se sustituye al emisor ni se deduce el pagador del huésped.
- Don Ramiro (cierre mensual). Ocupación reservada sobre 12 habitaciones por días del mes; solo confirmadas. Se atribuye la venta al mes de entrada o salida del tour. Referidos únicos identificados por agencia. Son criterios de cálculo propuestos, no mediciones de check-in.
- Fabricio (acceso). Solo ventas y propietario consultan cartera; lista restringida al guía asignado. En esta fase las cabeceras simulan identidad y no constituyen autenticación.
- Plantilla LEEME.md. Repositorios sobre Tabla en memoria, sin persistencia al reiniciar. HTTP delega en el servicio; no se añadió infraestructura externa.

### Uso

Ejecutar `go test ./...` y `go run .`. Fechas AAAA-MM-DD. Los POST de alta responden con id. Ejemplos en internal/transporte/hosteria_test.go.

- POST /habitaciones (Categoria), /huespedes (Nombre, Cedula; incluir id para completar), /agencias (Nombre).
- POST /reservas (HabitacionID, HuespedID, Entrada, Salida, Canal, TarifaPublica, Anticipo, AgenciaID opcional). Para bloqueo indicar Estado bloqueada, AgenciaID y omitir huésped y anticipo. Confirmar enviando id y datos completos.
- GET /habitaciones?fecha=2026-06-01 y /temporada?fecha=2026-06-01. PATCH /reservas/{id}/cancelada o /no_show.
- POST /salidas (Fecha, Guia, Operadora propia o nombre externo y Capacidad), /pasajes (SalidaID, HuespedID, TarifaPublica, Pagado, AgenciaID opcional). PATCH /pasajes/{id}/huesped/{h}.
- GET /salidas/{id}/pasajeros con X-Guia. PATCH /salidas/{id}/zarpada o /cancelada_mar.
- POST /facturas (Numero, Pagador, Importe y ReservaID o PasajeID).
- GET /informes/2026-06 y POST /agencias/{id}/abonos?centavos=500 con X-Rol ventas o propietario.

## Reunión 2

- Gaby (recepción): GET /panel carga habitaciones por día y salidas. WebSocket /ws?rol=recepcion avisa tras una escritura exitosa; se vuelve a consultar el estado al reconectar, sin sondeo continuo.
- Jairo (ventas): /panel?rol=ventas recibe solo cambios de pasajes y salidas. GET /salidas muestra cupos y motivos. PATCH /salidas/{id}/cancelada_mar indica cierre por mal mar y /cancelada_agencia cancela la salida completa a solicitud de la agencia, supuesto por confirmar. Esta última no genera automáticamente devolución. No se venden pasajes con cupo agotado o salida cerrada.
- Fabricio (servidor de 2 GB y sugerencias de colas): monolito modular Go, canales acotados de invalidación y un consumidor por conexión. Se descartan Kafka y RabbitMQ para avisos efímeros de una sola instancia. No hay entrega durable; el panel recupera el estado al reconectar. Los perfiles del panel siguen simulados como en la reunión 1.
- Jairo (cinco agencias): POST /graphql con Authorization Bearer y clave individual, sin parámetro para elegir otra agencia. Se evita un endpoint por combinación de campos. Configurar AGENCIAS_JSON como objeto JSON de claves privadas a identificadores numéricos, fuera del repositorio. Aprovisionar las agencias en el orden correspondiente al iniciar la memoria. Ejemplo de cuerpo: {"query":"{ reservas { id entrada salida estado } pasajes { id estado } salidas { fecha libres } saldoCentavos }"}.
- Fabricio (lectura de huéspedes e independencia): POST /importar con {"Cedula":"..."} usa un lector inyectado y una transacción de solo lectura con límite de dos segundos. Se evita consultar facturación al arrancar o en cada reserva. Si falla, devuelve 503 sin bloquear la operación local. Se supone PostgreSQL con vista huespedes(nombre,cedula) y FACTURACION_DSN de solo lectura; confirmar con el proveedor. La prueba usa un doble, no datos reales. El aislamiento no cubre la caída del proceso común.

## Reunión 3

- Jairo, falta de registro de pagos. En negocio/cartera.go y almacen/hosteria.go añadí un historial de pagos por factura. POST /pagos con X-Rol ventas o propietario y cuerpo {"FacturaID":1,"Importe":500,"Referencia":"transferencia-1"} registra centavos y fecha local, admite pagos parciales y evita duplicar una referencia. GET /agencias/1/facturas muestra movimientos, pendiente y mora. El abono general anterior no identifica una factura y no la liquida.
- Jairo, venta a pesar de una factura vencida. POST /facturas admite AgenciaID del pagador y Vencimiento (AAAA-MM-DD). Si la factura corresponde a una agencia, indicar su ID expresamente; no se infiere del huésped. Reservar y Vender comprueban la mora antes de guardar. Sin aprobación responden 409 sin ocupar habitación ni plaza. Supuesto: el propietario autoriza una venta mediante POST /agencias/1/autorizar con X-Rol propietario. La autorización es de un uso y los roles siguen simulados. El vencimiento se considera al día siguiente en Ecuador. Los anticipos no deben volver a cargarse como pagos.
- Fabricio, servicio que tarda cinco segundos o no responde. En consultas.go se evita consultar al proveedor cuando la cédula ya existe localmente, se conserva el límite de dos segundos del lector externo, fuera del bloqueo del negocio, y no se reintenta una llamada cobrada. Sin respuesta se informa 503. Se prueba con un proveedor simulado lento.
- Fabricio, costo por consulta y exceso mensual. En consultas.go, cartera.go y main.go se controla el consumo por agencia de GraphQL y por separado el total de intentos externos de importación, incluso fallidos. Se devuelve 429 al agotar la cuota. CONSULTAS_MES_AGENCIA y CONSULTAS_MES_PROVEEDOR son configurables; 1000 es un ejemplo de laboratorio, no una cifra del cliente. Se presume que el lector de facturación es el proveedor cobrado; no se proporcionó su contrato. Los contadores y pagos se reinician con el proceso como el resto de la plantilla.
- Verificación: internal/negocio/cartera_test.go cubre deuda, excepción, duplicados, abonos parciales, aislamiento de cuotas y demora.
