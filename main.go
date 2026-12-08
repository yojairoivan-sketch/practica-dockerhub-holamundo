// Hola Mundo web en Go: servidor HTTP con solo la biblioteca estándar.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"
)

// version se fija al compilar con -ldflags "-X main.version=1.0".
var version = "dev"

var pagina = template.Must(template.New("index").Parse(`<!DOCTYPE html>
<html lang="es">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Hola Mundo - Go + Docker</title>
  <style>
    body { font-family: system-ui, sans-serif; background: #f4f6f8; color: #1f2933;
           display: flex; min-height: 100vh; margin: 0; align-items: center; justify-content: center; }
    main { background: #fff; padding: 2.5rem 3rem; border-radius: 12px;
           box-shadow: 0 4px 16px rgba(0,0,0,.08); max-width: 32rem; }
    h1 { margin-top: 0; color: #0b6bcb; }
    dt { font-weight: 600; }
    dd { margin: 0 0 .6rem 0; font-family: ui-monospace, monospace; }
    footer { margin-top: 1.5rem; font-size: .9rem; color: #52606d; }
  </style>
</head>
<body>
  <main>
    <h1>¡Hola Mundo!</h1>
    <p>Aplicación web en Go empaquetada en una imagen Docker y publicada en Docker Hub.</p>
    <dl>
      <dt>Versión de la app</dt><dd>{{.Version}}</dd>
      <dt>Contenedor (hostname)</dt><dd>{{.Hostname}}</dd>
      <dt>Compilada con</dt><dd>{{.GoVersion}}</dd>
    </dl>
    <footer>Yojairo Rodriguez — Electiva 2, ITLA</footer>
  </main>
</body>
</html>
`))

func main() {
	healthcheck := flag.Bool("healthcheck", false, "consulta /health del servidor local y sale con 0 si responde")
	flag.Parse()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// La imagen final es "scratch" (sin shell ni curl), así que el
	// HEALTHCHECK del Dockerfile usa el mismo binario.
	if *healthcheck {
		os.Exit(comprobarSalud(port))
	}

	hostname, _ := os.Hostname()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		datos := map[string]string{
			"Version":   version,
			"Hostname":  hostname,
			"GoVersion": runtime.Version(),
		}
		if err := pagina.Execute(w, datos); err != nil {
			log.Printf("error al generar la página: %v", err)
		}
	})
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "ok")
	})

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           registrar(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Apagado ordenado cuando Docker envía SIGTERM (docker stop).
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("Hola Mundo %s escuchando en el puerto %s", version, port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("error del servidor: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("apagando el servidor...")
	apagado, cancelar := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelar()
	if err := srv.Shutdown(apagado); err != nil {
		log.Printf("error al apagar: %v", err)
	}
}

// registrar escribe en el log cada petición (se ve con docker logs).
// /health no se registra: el HEALTHCHECK lo consulta cada 30 s.
func registrar(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health" {
			next.ServeHTTP(w, r)
			return
		}
		inicio := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s (%s)", r.RemoteAddr, r.Method, r.URL.Path, time.Since(inicio))
	})
}

func comprobarSalud(port string) int {
	cliente := http.Client{Timeout: 2 * time.Second}
	resp, err := cliente.Get("http://127.0.0.1:" + port + "/health")
	if err != nil {
		fmt.Fprintln(os.Stderr, "healthcheck:", err)
		return 1
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		fmt.Fprintln(os.Stderr, "healthcheck: estado", resp.StatusCode)
		return 1
	}
	return 0
}
