# Build stage
FROM golang:1.18-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /app/app .

# Run stage
FROM alpine:3.12
RUN mkdir "/app"
WORKDIR "/app"
COPY --from=builder /app/app /app/app
ENTRYPOINT ["./app"]
