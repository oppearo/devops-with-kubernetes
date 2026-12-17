FROM golang:1.27.1 AS builder

WORKDIR /app
COPY go.mod *.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -o /todo-backend

FROM gcr.io/distroless/base-debian12

COPY --from=builder /todo-backend /todo-backend
EXPOSE 3003
CMD ["/todo-backend"]
