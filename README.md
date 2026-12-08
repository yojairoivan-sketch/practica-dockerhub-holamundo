# Práctica — Ciclo completo de DevOps: Hola Mundo en Docker Hub

Aplicación web "Hola Mundo" en **Go**, empaquetada con un `Dockerfile` y publicada en Docker Hub.

**Imagen en Docker Hub:** https://hub.docker.com/r/yojairo/hola-mundo-go

**Código fuente:** https://github.com/yojairoivan-sketch/practica-dockerhub-holamundo

## Objetivo

Recorrer el ciclo completo: escribir la app → construir la imagen con Docker → probarla en local → subirla a un registro público (Docker Hub) → descargarla y ejecutarla desde cualquier máquina.

## Estructura

```
.
├── main.go         # Servidor web en Go (solo biblioteca estándar)
├── go.mod          # Módulo de Go
├── Dockerfile      # Build multi-etapa: golang:1.27-alpine → scratch
├── .dockerignore   # Deja fuera del contexto lo que no hace falta
└── README.md
```

## La aplicación

- `GET /` → página "¡Hola Mundo!" con la versión de la app, el hostname del contenedor y la versión de Go.
- `GET /health` → responde `ok` (lo usa el `HEALTHCHECK`).
- Puerto configurable con la variable `PORT` (por defecto `8080`).
- Escribe cada petición en el log (`docker logs`) y se apaga de forma ordenada con `docker stop`.

## El Dockerfile

- **Etapa 1 (`golang:1.27-alpine`)**: compila un binario estático (`CGO_ENABLED=0`). La versión se inyecta con `--build-arg VERSION=...`.
- **Etapa 2 (`scratch`)**: imagen vacía con solo el binario, así que pesa unos **4 MB**.
- Corre con un usuario sin privilegios (`USER 65532`).
- `HEALTHCHECK` que usa el mismo binario (`/holamundo -healthcheck`), porque `scratch` no trae `curl` ni shell.

## Comandos

### 1. Construir la imagen

```bash
docker build --build-arg VERSION=1.0 -t hola-mundo-go:1.0 .
```

### 2. Probar en local

```bash
docker run -d --name hola -p 8083:8080 hola-mundo-go:1.0
```

Abrir http://localhost:8083 (el contenedor debe salir como `healthy` en `docker ps`).

```bash
docker rm -f hola
```

### 3. Subir a Docker Hub

```bash
docker login
docker tag hola-mundo-go:1.0 yojairo/hola-mundo-go:1.0
docker tag hola-mundo-go:1.0 yojairo/hola-mundo-go:latest
docker push yojairo/hola-mundo-go:1.0
docker push yojairo/hola-mundo-go:latest
```

### 4. Ejecutar desde Docker Hub (en cualquier máquina)

```bash
docker pull yojairo/hola-mundo-go:latest
docker run -d --name hola -p 8083:8080 yojairo/hola-mundo-go:latest
```

Abrir http://localhost:8083.

## Etiquetas publicadas

| Etiqueta | Descripción |
|----------|-------------|
| `1.0`    | Primera versión |
| `latest` | Apunta a la versión más reciente (hoy `1.0`) |

---
Yojairo Rodriguez — Electiva 2, ITLA
