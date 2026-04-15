FROM golang:1.25-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /todo-api ./main.go

FROM alpine:3.22
WORKDIR /app
COPY --from=builder /todo-api /app/todo-api

EXPOSE 8080
CMD ["/app/todo-api"]
