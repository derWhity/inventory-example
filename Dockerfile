FROM golang:alpine AS builder

RUN echo "Downloading software" && \
    apk add --no-cache git openssh alpine-sdk gcc-go

COPY . /go/src/github.com/derWhity/inventory-example
WORKDIR /go/src/github.com/derWhity/inventory-example
ENV CGO_ENABLED=1
RUN go test ./... && \
    go build -o inventory

# The final image
FROM alpine
COPY --from=builder /go/src/github.com/derWhity/inventory-example/inventory /opt/app/
COPY --from=builder /go/src/github.com/derWhity/inventory-example/dbmigrations/ /opt/app/dbmigrations/
WORKDIR /opt/app
RUN echo "Creating application user" && \
    adduser \
    --disabled-password \
    --gecos "" \
    --home "/nonexistent" \
    --shell "/sbin/nologin" \
    --no-create-home \
    --uid "10001" \
    "appuser" && \
    chown -R appuser:appuser /opt/app
USER appuser:appuser
CMD ["./inventory"]
