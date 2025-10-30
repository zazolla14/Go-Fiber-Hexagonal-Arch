FROM alpine:3.22.0

# Install certificates and timezone support
RUN apk add --no-cache ca-certificates tzdata

# Copy your Go executable to the container
COPY build/_output/consumer/bulk_create_product_consumer /usr/local/bin/bulk_create_product_consumer

# Command to run your executable
CMD ["bulk_create_product_consumer"]
