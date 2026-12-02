FROM golang:1.25.6 AS builder
WORKDIR /app
COPY . .
RUN go build -o ironlog-api ./cmd/api/

FROM debian:bookworm-slim
WORKDIR /app
COPY --from=builder /app/ironlog-api .
EXPOSE 8080
CMD ["./ironlog-api"]
