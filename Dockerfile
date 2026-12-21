FROM node:24 AS frontend
WORKDIR /app/frontend
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

FROM golang:1.27.5 AS backend
WORKDIR /app/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN go build -o /server ./cmd/api

FROM debian:trixie-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates ffmpeg && rm -rf /var/lib/apt/lists/*
WORKDIR /app/backend
COPY --from=backend /server /usr/local/bin/server
COPY --from=frontend /app/frontend /app/frontend
RUN mkdir -p /app/backend/uploads
EXPOSE 18080
CMD ["server"]
