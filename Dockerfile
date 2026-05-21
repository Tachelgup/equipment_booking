FROM golang:1.25-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/web ./cmd/web
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/migrate ./cmd/migrate
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/seed ./cmd/seed

FROM alpine:3.22

WORKDIR /app

COPY --from=builder /bin/web /app/web
COPY --from=builder /bin/migrate /app/migrate
COPY --from=builder /bin/seed /app/seed
COPY migrations /app/migrations
COPY seed /app/seed-data
COPY internal/templates /app/internal/templates
COPY internal/static /app/internal/static

EXPOSE 8080

CMD ["/app/web"]
