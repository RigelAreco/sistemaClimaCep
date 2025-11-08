# Etapa 1: Build
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
RUN go build -o /service-a

# Etapa 2: Execução
FROM alpine:latest
WORKDIR /
COPY --from=builder /service-a /service-a
EXPOSE 8080
CMD ["/service-a"]