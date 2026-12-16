package transporte

import (
	"context"
	"encoding/json"
	"examen/internal/negocio"
	"examen/internal/respuesta"
	"github.com/coder/websocket"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"net/http"
	"strings"
	"sync"
	"time"
)

type avisos struct {
	mu       sync.Mutex
	usuarios map[chan struct{}]string
}

func (a *avisos) publicar(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)
		if ww.Status() < 200 || ww.Status() >= 300 || (r.Method != "POST" && r.Method != "PATCH") || r.URL.Path == "/graphql" {
			return
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		for ch, rol := range a.usuarios {
			if rol == "ventas" && !strings.HasPrefix(r.URL.Path, "/salidas") && !strings.HasPrefix(r.URL.Path, "/pasajes") {
				continue
			}
			select {
			case ch <- struct{}{}:
			default:
			}
		}
	})
}
func (a *avisos) conectar(w http.ResponseWriter, r *http.Request) {
	rol := r.URL.Query().Get("rol")
	if rol != "ventas" && rol != "recepcion" {
		respuesta.Error(w, 403, "perfil inválido")
		return
	}
	c, e := websocket.Accept(w, r, nil)
	if e != nil {
		return
	}
	defer c.CloseNow()
	ctx := c.CloseRead(r.Context())
	ch := make(chan struct{}, 1)
	a.mu.Lock()
	a.usuarios[ch] = rol
	a.mu.Unlock()
	defer func() { a.mu.Lock(); delete(a.usuarios, ch); a.mu.Unlock() }()
	select {
	case ch <- struct{}{}:
	default:
	}
	for {
		select {
		case <-ctx.Done():
			return
		case <-ch:
			t, cancel := context.WithTimeout(ctx, 3*time.Second)
			e = c.Write(t, websocket.MessageText, []byte("actualizar"))
			cancel()
			if e != nil {
				return
			}
		}
	}
}
func Aplicacion(r chi.Router, s *negocio.Servicio, l negocio.LectorHuesped, claves map[string]int, espera time.Duration) {
	a := &avisos{usuarios: map[chan struct{}]string{}}
	r.Get("/ws", a.conectar)
	r.Group(func(r chi.Router) {
		r.Use(middleware.Timeout(espera), a.publicar)
		Rutas(r, s)
		r.Post("/graphql", consultas(s, claves))
		r.Post("/importar", func(w http.ResponseWriter, r *http.Request) {
			var b struct{ Cedula string }
			if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&b) != nil {
				respuesta.Error(w, 400, "JSON inválido")
				return
			}
			id, e := s.Importar(r.Context(), l, b.Cedula)
			if e == negocio.ErrExterno {
				respuesta.Error(w, 503, e.Error())
				return
			}
			devolver(w, 201, map[string]int{"id": id}, e)
		})
		r.Get("/salidas", func(w http.ResponseWriter, r *http.Request) { respuesta.JSON(w, 200, s.Cupos()) })
		r.Get("/panel", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write([]byte(panel))
		})
	})
}

const panel = `<!doctype html><html lang="es"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>Punta Jorobada</title><style>body{font:17px system-ui;background:#eef6f5;color:#123d42;margin:5% auto;padding:0 5%;max-width:860px}section{padding:16px;background:white;margin:10px 0;border-left:5px solid #007575}input,select{padding:10px;font:inherit}</style>
<h1>Hostería Punta Jorobada</h1><select id="rol"><option>recepcion</option><option>ventas</option></select> <input id="dia" type="date"> <span id="conexion"></span>
<h2>Salidas y cupos</h2><div id="lista"></div><div id="cuartos"><h2>Habitaciones</h2><div id="habitaciones"></div></div>
<script>
dia.value=new Date().toLocaleDateString('sv-SE',{timeZone:'America/Guayaquil'});
function pintar(el,datos,descripcion){el.replaceChildren();for(const x of datos){let n=document.createElement('section');n.textContent=descripcion(x);el.append(n)}if(!datos.length)el.textContent='Sin registros'}
let version=0;
async function cargar(){let v=++version;cuartos.hidden=rol.value==='ventas';try{
let sal=await(await fetch('/salidas')).json();if(v!==version)return;
pintar(lista,sal,x=>'Salida '+x.ID+' · '+x.Fecha+' · '+x.Operadora+' · '+x.Estado+' · Cupos libres: '+x.Libres);
if(!cuartos.hidden&&dia.value){let h=await(await fetch('/habitaciones?fecha='+dia.value)).json();if(v===version)pintar(habitaciones,h,x=>'Habitación '+x.id+' · '+x.Categoria+' · '+x.Estado)}
}catch{conexion.textContent='Error de consulta'}}
function conectar(){let ws=new WebSocket((location.protocol==='https:'?'wss://':'ws://')+location.host+'/ws?rol='+rol.value);ws.onmessage=()=>{conexion.textContent='En línea';cargar()};ws.onclose=()=>{conexion.textContent='Reconectando…';setTimeout(conectar,2500)}}
rol.onchange=()=>location.search='?rol='+rol.value;rol.value=new URLSearchParams(location.search).get('rol')==='ventas'?'ventas':'recepcion';dia.onchange=cargar;conectar()
</script></html>`
