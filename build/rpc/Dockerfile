FROM alpine:3.22.0

ENV GRPC_HEALTH_PROBE_VERSION=v0.4.38

# Install certificates and timezone support
RUN apk add --no-cache ca-certificates tzdata
RUN wget -qO/bin/grpc_health_probe https://github.com/grpc-ecosystem/grpc-health-probe/releases/download/${GRPC_HEALTH_PROBE_VERSION}/grpc_health_probe-linux-arm64 && \
    chmod +x /bin/grpc_health_probe

# Copy your Go executable to the container
COPY build/_output/rpc /usr/local/bin/rpc

# Command to run your executable
CMD ["rpc"]
