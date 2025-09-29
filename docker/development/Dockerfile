FROM golang:1.22-alpine

WORKDIR /app

# Install build dependencies
RUN apk add --no-cache gcc musl-dev git

# Install Air for live reload
RUN go install github.com/cosmtrek/air@latest

# Install golang-migrate
RUN wget -O - https://github.com/golang-migrate/migrate/releases/download/v4.17.0/migrate.linux-amd64.tar.gz | tar xvz -C /usr/local/bin/ migrate && \
    chmod +x /usr/local/bin/migrate

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy the rest of the application
COPY . .

# Build the application
RUN go build -o /app/bin/tasky-api ./cmd/api/main.go

# Expose the application port
EXPOSE 8080

# Command to run the application
CMD ["/app/bin/tasky-api"]
