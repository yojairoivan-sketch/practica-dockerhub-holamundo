# syntax=docker/dockerfile:1

# ---- Etapa 1: compilar el binario con el SDK de Go ----
FROM golang:1.27-alpine AS build
WORKDIR /src

COPY go.mod ./
COPY main.go ./

# Binario estático (sin CGO) para que funcione en una imagen vacía.
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath \
    -ldflags="-s -w -X main.version=${VERSION}" \
    -o /out/holamundo .

# ---- Etapa 2: imagen final mínima (solo el binario) ----
FROM scratch

ARG VERSION=dev
LABEL org.opencontainers.image.title="hola-mundo-go" \
      org.opencontainers.image.description="Hola Mundo web en Go - Electiva 2 (DevOps), ITLA" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.authors="Yojairo Rodriguez"

COPY --from=build /out/holamundo /holamundo

ENV PORT=8080
EXPOSE 8080

# Usuario sin privilegios (no hace falta crearlo en scratch).
USER 65532:65532

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD ["/holamundo", "-healthcheck"]

ENTRYPOINT ["/holamundo"]
