FROM golang:1.27 AS build
WORKDIR /verdict/api
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 go build -o /bin/main ./main.go


FROM alpine:3.24
COPY --from=build /bin/main /bin/main
EXPOSE 8080
CMD ["/bin/main"]
