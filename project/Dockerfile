FROM golang:1.27 AS builder

WORKDIR /app

COPY go.mod ./

COPY *.go ./
COPY templates ./templates/
RUN CGO_ENABLED=0 go build -o todo_app .


FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=builder /app/todo_app /todo_app

EXPOSE 8080
CMD ["/todo_app"]
