# Use the official Golang image
FROM golang:1.26-alpine

# Set the working directory
WORKDIR /app

# Copy the dependency files first (for caching)
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the code
COPY . .

# Build the application
RUN go build -o main .

# Expose the port your Fiber app uses
EXPOSE 3000

# Run the app
CMD ["./main"]