FROM golang:1.25-alpine AS builder
WORKDIR /app
RUN apk add --no-cache git ca-certificates make

COPY go.mod go.sum vendor/ ./
COPY . .

RUN make docker-build

FROM alpine:3.20
WORKDIR /app
RUN apk add --no-cache ca-certificates && adduser -D appuser
COPY --from=builder /app/app ./app
COPY --from=builder /app/migrate ./migrate
COPY --from=builder /app/config ./config
COPY --from=builder /app/migrations ./migrations
COPY deployment/entrypoint.sh ./entrypoint.sh
RUN chmod +x entrypoint.sh
ENV ENVIRONMENT=application SERVER_ADDRESS=":3000"
EXPOSE 3000
USER appuser
ENTRYPOINT ["./entrypoint.sh"]
