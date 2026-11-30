FROM golang:1.27 AS build
WORKDIR /verdict
COPY go.mod ./
COPY api ./api
RUN CGO_ENABLED=0 go build -o /bin/main ./api/main.go


FROM alpine:3.24
COPY --from=build /bin/main /bin/main
EXPOSE 8080
CMD ["/bin/main"]