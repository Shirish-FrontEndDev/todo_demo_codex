FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /todo-api ./cmd/api

FROM alpine:3.20
WORKDIR /app
COPY --from=builder /todo-api /usr/local/bin/todo-api
EXPOSE 8080
CMD ["todo-api"]
