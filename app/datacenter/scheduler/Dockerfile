FROM golang:alpine AS builder

LABEL stage=gobuilder

ENV CGO_ENABLED 0

RUN apk update --no-cache && apk add --no-cache tzdata

WORKDIR /build

ADD go.mod .
ADD go.sum .
RUN go mod download
COPY . .
COPY app/datacenter/etc /app/etc
COPY app/datacenter/scheduler/etc /app/scheduler/etc

RUN go build -ldflags="-s -w" -o /app/datacenter/scheduler app/datacenter/scheduler/scheduler.go
FROM alpine:latest

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=builder /usr/share/zoneinfo/Asia/Shanghai /usr/share/zoneinfo/Asia/Shanghai
ENV TZ Asia/Shanghai

WORKDIR /app
COPY --from=builder /app/datacenter/scheduler /app/datacenter/scheduler
COPY --from=builder /app/etc /app/etc
COPY --from=builder /app/scheduler/etc /app/scheduler/etc

CMD ["./datacenter/scheduler", "-f", "scheduler/etc/scheduler.yaml"]
