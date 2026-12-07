FROM golang:1.23-apline AS builder
WORKDIR /src
COPY god.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLE=0 GOOS=linux go build -ldflags="-s -w" -o /app/server main.go

FROM alpine:3.20
RUN addgroup -S appgroup && adduser -S appuser -G appgroup
WORKDIR /app
COPY --from=builder /app/server .
USER appuser
EXPOSE 8080
CMD ["./server"]