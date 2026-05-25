FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o forest-core ./cmd/main.go

FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/forest-core .
COPY --from=builder /app/migrations ./migrations

RUN mkdir -p uploads

EXPOSE 8080

CMD ["./forest-core"]
