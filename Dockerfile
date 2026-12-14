
# Build the Go application
FROM golang:1.27.3-alpine AS builder

WORKDIR /app

# Download dependencies in their own layer, so source changes do not repeat it.
# The wildcard makes go.sum optional: it does not exist until a dependency is added.
COPY go.mod go.sum* ./
RUN go mod download

COPY . .

RUN go test ./...
RUN CGO_ENABLED=0 GOOS=linux go build -o /company-service ./cmd/company-membership

# Run the compiled application
FROM alpine:3.24 AS production

RUN apk add --no-cache ca-certificates

COPY --from=builder /company-service /company-service

USER 65532:65532

EXPOSE 8080

ENTRYPOINT ["/company-service"]
