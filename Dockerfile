# Estágio 1: build
FROM golang:alpine AS builder
ENV GOTOOLCHAIN=auto
WORKDIR /app
COPY . .
RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o vps-monitor .

# Estágio 2: imagem final (sem Go, só o binário)
FROM alpine:3.19
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /app
COPY --from=builder /app/vps-monitor .
ENV MONITOR_TRIGGER_PORT=9191
EXPOSE 9191
CMD ["./vps-monitor"]
