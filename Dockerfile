FROM golang:1.27.3-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY config ./config
COPY cmd ./cmd
COPY api ./api
COPY providers ./providers
COPY internal ./internal

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o inference-gateway ./cmd/gateway/main.go

FROM gcr.io/distroless/static-debian13:nonroot
WORKDIR /app
COPY --from=builder /app/inference-gateway .
ENV SERVER_HOST=0.0.0.0
EXPOSE 8080
CMD ["./inference-gateway"]
