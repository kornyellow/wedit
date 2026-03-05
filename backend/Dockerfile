# STAGE: BUILD
FROM golang:1.26-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY ./ ./

RUN go build -o wedit-api ./cmd/api/main.go

# STAGE: RUN
FROM alpine:latest
WORKDIR /app

COPY --from=builder /app/wedit-api ./
RUN mkdir -p /app/uploads

EXPOSE 8080

CMD ["./wedit-api"]
