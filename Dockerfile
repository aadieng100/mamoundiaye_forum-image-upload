# Use a base image
FROM golang:1.20-alpine

# Set the working directory inside the container
WORKDIR /app

# Définissez la variable CGO_ENABLED
ENV CGO_ENABLED=1

# Copy the necessary files from the host to the container
COPY . /app

RUN apk add --no-cache gcc musl-dev

#install packages
RUN go mod download 

# Build the Go application
RUN go build -o server


# Expose a port for the Go application
EXPOSE 8080

# Set metadata labels
LABEL version="1.0" \
      authors="abel; alogou; alpapie; fanfan; xander" \
      description="Forum"

# Set the command to run when the container starts
CMD ["./server"]
