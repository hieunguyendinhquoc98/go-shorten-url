FROM golang:1.25.3 AS builder

WORKDIR /app

COPY . .

RUN make build

FROM alpine:3.20
WORKDIR /app

COPY --from=builder /app/build/app .
COPY --from=builder /app/config config

ENV ENVIRONMENT=production
EXPOSE 3000

ENTRYPOINT ["./app"]