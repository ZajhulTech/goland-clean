# Etapa de construcción
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Instala dependencias necesarias (si usas CGo o paquetes nativos)
RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod tidy

COPY . .

RUN go build -o /app/main ./cmd/main.go

# Etapa de producción
FROM alpine:3.22.0

# Crear un usuario sin privilegios
RUN adduser -D -g '' appuser

# Copiar el binario desde el builder
COPY --from=builder /app/main /app/main

# Cambiar permisos y usar usuario no-root
USER appuser

# Establecer directorio de trabajo
WORKDIR /app

# Ejecutar la app
CMD ["./main"]