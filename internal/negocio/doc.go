// Package negocio es la capa que decide: las entidades de su caso, sus reglas,
// los errores con nombre, el servicio con los casos de uso y la interfaz del
// repositorio que el servicio necesita (la cumple un tipo de internal/almacen).
//
// No importa net/http ni chi: así sus reglas se prueban sin encender el servidor.
// Puede renombrar el paquete con el nombre de su caso, o dividirlo en varios.
package negocio
