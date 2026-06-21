FROM golang:1.26-alpine AS builder

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /app_bin ./cmd/signaling/main.go

FROM alpine:latest

RUN apk --no-cache add ca-certificates

COPY --from=builder /app_bin /signaling

EXPOSE 8080

CMD ["/signaling"]