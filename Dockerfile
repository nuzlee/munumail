FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o munumail .

FROM alpine:3.21
WORKDIR /app
RUN apk add --no-cache ca-certificates
COPY --from=builder /app/munumail /usr/local/bin/munumail

EXPOSE 2106 8687 1110
ENV MUNUMAIL_HOST=0.0.0.0
ENTRYPOINT ["munumail", "--no-config", "--no-open"]
