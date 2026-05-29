# Stage 1: build the binary
FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY go.mod go.sum  ./
RUN go mod download
COPY . .
# CHANGED: point build command to main file path
RUN CGO_ENABLED=0 GOOS=linux go build -o auth-service ./cmd/auth

# Stage 2: Minimal runtime image
FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/auth-service .
EXPOSE 8080
CMD [ "./auth-service" ]