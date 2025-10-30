FROM alpine:3.22.0

# Install certificates and timezone support
RUN apk add --no-cache ca-certificates tzdata

# Copy your Go executable to the container
COPY build/_output/consumer/trigger_delete_product_consumer /usr/local/bin/trigger_delete_product_consumer

# Command to run your executable
CMD ["trigger_delete_product_consumer"]
