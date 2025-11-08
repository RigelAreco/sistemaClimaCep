# Etapa 1: Build
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
RUN go build -o /service-b

# Etapa 2: Execução
FROM alpine:latest
WORKDIR /
COPY --from=builder /service-b /service-b
EXPOSE 8081
CMD ["/service-b"]