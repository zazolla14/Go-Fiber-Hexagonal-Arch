FROM alpine:3.22.0

# Install certificates and timezone support
RUN apk add --no-cache ca-certificates tzdata

# Copy your Go executable to the container
COPY build/_output/gateway /usr/local/bin/gateway

# Command to run your executable
CMD ["gateway"]
