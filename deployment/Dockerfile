# Use an official Golang runtime as a base image
FROM golang:latest AS builder

WORKDIR /app

# Copy the local code to the container
COPY .. .

# Build the Golang application
RUN make build

# Use a minimal Alpine image as the final base image
FROM alpine:latest

WORKDIR /app

# Copy the necessary files from the builder stage
COPY --from=builder /app/build/apis .
COPY --from=builder /app/configs configs
# Expose the port on which the Golang service will run
EXPOSE 3000

# Set the entry point for the container
ENTRYPOINT ["./apis"]