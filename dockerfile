# Etapa 1: build
FROM golang:1.24 AS builder

WORKDIR /app

# Copiar go.mod y go.sum para cachear dependencias
COPY go.mod go.sum ./
RUN go mod download

# Copiar todo el proyecto
COPY . .

# Compilar la API (main.go está en cmd/api)
RUN go build -o server ./cmd/api

# Compilar el binario para ejecutar migraciones (main.go está en cmd/migrate)
RUN go build -o migrate ./cmd/migrate

# Etapa 2: runtime
FROM debian:bookworm-slim

WORKDIR /app

# Instalar dependencias necesarias para conectar con PostgreSQL
RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    postgresql-client \
    && rm -rf /var/lib/apt/lists/*

# Copiar binarios desde builder
COPY --from=builder /app/server .
COPY --from=builder /app/migrate .

# Copiar configs y migrations si son necesarios en runtime
COPY configs ./configs
COPY internal/db/migrations ./migrations

EXPOSE 8080

# Iniciar API por defecto
CMD ["./server"]
