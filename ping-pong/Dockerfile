# Stage 1: build

FROM golang:1.27.2 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY *.go ./

RUN CGO_ENABLED=0 GOOS=linux go build -o /ping-pong

# Stage 2: running the built binary

FROM gcr.io/distroless/base-debian12 AS build-release-stage

WORKDIR /

COPY --from=builder /ping-pong /ping-pong

ENV PORT=5000

EXPOSE 5000

CMD ["/ping-pong"]
