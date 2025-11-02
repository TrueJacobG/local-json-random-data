FROM golang:1.25.3-alpine AS builder
WORKDIR /src

RUN apk add --no-cache git

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app .

FROM scratch
COPY --from=builder /app /app

EXPOSE 60001
ENTRYPOINT ["/app"]