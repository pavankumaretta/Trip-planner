FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /trip-api ./cmd/server

FROM alpine:3.20
RUN adduser -D appuser
WORKDIR /app
COPY --from=build /trip-api /usr/local/bin/trip-api
RUN mkdir -p /app/data && chown -R appuser:appuser /app
USER appuser
EXPOSE 8080
CMD ["trip-api"]
