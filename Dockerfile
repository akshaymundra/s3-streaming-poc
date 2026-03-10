FROM golang:1.25-alpine AS dev

WORKDIR /app

RUN go install github.com/air-verse/air@v1.61.7

COPY go.mod .
COPY go.sum .

RUN go mod download

COPY . .

EXPOSE 3000

CMD ["air", "-c", ".air.toml"]

FROM golang:latest AS build

WORKDIR /app

COPY go.mod .
COPY go.sum .

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/s3-streaming ./cmd/s3-streaming

FROM alpine:latest

WORKDIR /app

# Install CA certificates for AWS API calls over HTTPS.
RUN apk add --no-cache ca-certificates \
	&& addgroup -S appgroup \
	&& adduser -S appuser -G appgroup

COPY --from=build /bin/s3-streaming /app/s3-streaming

ENV SERVER_PORT=3000

EXPOSE 3000

USER appuser

CMD ["/app/s3-streaming"]
