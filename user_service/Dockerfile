# Use Go base image
FROM golang:latest

# Set working directory
WORKDIR /app

# Copy files
COPY go.mod ./
COPY go.sum ./
RUN go mod download

COPY . .

# Build the Go app
RUN go build -o main ./cmd

# Run the app
CMD ["./main"]
