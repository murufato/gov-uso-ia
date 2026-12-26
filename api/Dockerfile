# ---------- fase 1: compila ----------

# imagem base da compilação
FROM golang:1.27-alpine AS build

# criacao da pasta de trabalho
WORKDIR /app

# instalando as dependencias
COPY go.mod go.sum ./
RUN go mod download

# compilacao
COPY . .
RUN CGO_ENABLED=0 go build -o /app/api ./cmd/api

# ---------- estágio 2: roda ----------

# imagem base
FROM gcr.io/distroless/static-debian12:nonroot

# pega o binário da fase 1
COPY --from=build /app/api /api

# configura e executa
ENV PORT=8080
EXPOSE 8080
USER nonroot
ENTRYPOINT ["/api"]