# Práctica — Ciclo completo de DevOps: Hola Mundo en Docker Hub

Aplicación web "Hola Mundo" en **Go**, empaquetada con un `Dockerfile` y publicada en Docker Hub.

**Imagen en Docker Hub:** https://hub.docker.com/r/yojairo/hola-mundo-go

**Código fuente:** https://github.com/yojairoivan-sketch/practica-dockerhub-holamundo

**App en producción (Render):** https://hola-mundo-go-fjh8.onrender.com

[![CI/CD](https://github.com/yojairoivan-sketch/practica-dockerhub-holamundo/actions/workflows/ci-cd.yml/badge.svg)](https://github.com/yojairoivan-sketch/practica-dockerhub-holamundo/actions/workflows/ci-cd.yml)

## Objetivo

Recorrer el ciclo completo: escribir la app → construir la imagen con Docker → probarla en local → subirla a un registro público (Docker Hub) → descargarla y ejecutarla desde cualquier máquina.

## Estructura

```
.
├── main.go         # Servidor web en Go (solo biblioteca estándar)
├── go.mod          # Módulo de Go
├── Dockerfile      # Build multi-etapa: golang:1.27-alpine → scratch
├── .dockerignore   # Deja fuera del contexto lo que no hace falta
├── .github/workflows/ci-cd.yml  # Pipeline: build → prueba → Docker Hub → Render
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

## CI/CD con GitHub Actions (build → Docker Hub → Render)

El workflow [`.github/workflows/ci-cd.yml`](.github/workflows/ci-cd.yml) corre en cada push a `main` (y a mano con *Run workflow*):

1. **`build-push` — Construir, probar y subir a Docker Hub**
   - Construye la imagen con Buildx (con caché de GitHub Actions) e inyecta la versión `1.<número de ejecución>`.
   - **Prueba de humo**: arranca el contenedor y con `curl` comprueba `/health` y que la página diga "Hola Mundo" con la versión nueva. Si falla, no se publica nada.
   - Inicia sesión en Docker Hub con un *access token* y sube las etiquetas `latest`, `1.<n>` y `sha-<commit>`.
2. **`deploy` — Desplegar en producción (Render)**
   - Llama a la API de Render (`POST /v1/services/{id}/deploys`) con la imagen exacta recién subida (fijada por *digest*).
   - Consulta el estado del deploy hasta que queda `live` (o falla el job si el deploy falla).
   - Verifica la URL pública: `/health` y la versión nueva en la página.

### Secrets del repositorio

| Secret | Para qué |
|--------|----------|
| `DOCKERHUB_TOKEN` | Access token de Docker Hub (Read & Write) para `docker login` |
| `RENDER_API_KEY`  | API key de Render para lanzar y consultar el deploy |

El usuario de Docker Hub, el ID del servicio de Render y la URL de la app no son secretos y van como `env` en el workflow.

### Servicio en Render

Web Service (plan Free) creado desde la imagen `docker.io/yojairo/hola-mundo-go:latest`, con *Health Check Path* `/health`. Render pasa la variable `PORT` (10000) y la app la respeta. En el plan gratis el servicio se duerme tras un rato sin visitas: la primera petición puede tardar ~1 minuto.

## Etiquetas publicadas

| Etiqueta | Descripción |
|----------|-------------|
| `1.0`    | Primera versión (subida a mano) |
| `1.<n>`  | Versiones publicadas por el pipeline (`n` = número de ejecución) |
| `sha-<commit>` | Imagen de cada commit |
| `latest` | Apunta a la versión más reciente |

---
Yojairo Rodriguez — Electiva 2, ITLA
