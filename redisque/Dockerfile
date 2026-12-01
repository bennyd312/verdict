FROM golang:1.24 AS build
WORKDIR /redisque
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 go build -o /bin/main ./main.go

FROM alpine:3.24
COPY --from=build /bin/main /bin/main
EXPOSE 6379
CMD ["/bin/main -port 8792 -redis-host localhost -redis-port 6379"]