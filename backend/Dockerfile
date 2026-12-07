FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/ ./cmd/...

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata && adduser -D -u 10001 app
WORKDIR /app
COPY --from=build /out/ /app/bin/
USER app
ENV TZ=Asia/Jakarta
# Tiap service menimpa entrypoint ini di docker-compose (mis. /app/bin/rekening).
ENTRYPOINT ["/app/bin/nasabah"]
