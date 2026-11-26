# Estágio 1: build
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod ./
RUN go mod tidy
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o vps-monitor .

# Estágio 2: imagem final (sem Go, só o binário)
FROM alpine:3.19
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /app
COPY --from=builder /app/vps-monitor .
EXPOSE 8080
CMD ["./vps-monitor"]
