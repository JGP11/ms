# Imagen completa de la aplicación: la web compilada y el servidor Go en un solo
# servicio. El servidor entrega la web y la API desde el mismo origen, así que no hay
# CORS ni URL de API que configurar.
#
# Etapa 1: compila la web.
FROM node:22-alpine AS web
WORKDIR /web
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# Etapa 2: compila el servidor.
FROM golang:1.23-alpine AS servidor
WORKDIR /src
COPY backend/go.* ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -trimpath -o /ms-server ./cmd/server

# Etapa 3: imagen final, mínima.
FROM alpine:3.20
# Los certificados hacen falta para consultar la MLB Stats API por HTTPS.
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=servidor /ms-server /app/ms-server
COPY --from=web /web/dist /app/web
ENV PORT=10000 \
    WEB_DIR=/app/web
EXPOSE 10000
CMD ["/app/ms-server"]