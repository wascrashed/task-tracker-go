FROM golang:1.24-alpine AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o task-api ./api

FROM alpine:3.20

WORKDIR /app
RUN adduser -D appuser

COPY --from=build /app/task-api /app/task-api

USER appuser
EXPOSE 8080

CMD ["/app/task-api"]
