FROM golang:1.20.3-alpine AS builder

LABEL stage=gobuilder

ENV CGO_ENABLED 1

RUN apk update --no-cache && apk add --no-cache tzdata
RUN apk --update --no-cache add g++

WORKDIR /build

ADD go.mod .
ADD go.sum .
RUN go mod download
COPY . .
COPY app/datacenter/etc /app/etc
COPY app/datacenter/taskqueue/etc /app/taskqueue/etc

RUN go build -ldflags="-s -w" -o /app/datacenter/taskqueue app/datacenter/taskqueue/taskqueue.go
FROM alpine:latest

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=builder /usr/share/zoneinfo/Asia/Shanghai /usr/share/zoneinfo/Asia/Shanghai
ENV TZ Asia/Shanghai

WORKDIR /app
COPY --from=builder /app/datacenter/taskqueue /app/datacenter/taskqueue
COPY --from=builder /app/etc /app/etc
COPY --from=builder /app/taskqueue/etc /app/taskqueue/etc

CMD ["./datacenter/taskqueue", "-f", "etc/datacenter-api.yaml", "-tf", "taskqueue/etc/taskqueue.yaml"]
