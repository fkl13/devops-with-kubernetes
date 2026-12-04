FROM golang:1.27

WORKDIR /app

COPY go.mod ./

COPY . .
RUN go build -o log_output ./...

CMD ["/app/log_output"]
