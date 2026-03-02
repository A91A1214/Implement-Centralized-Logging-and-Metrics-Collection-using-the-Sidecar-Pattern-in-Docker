FROM golang:1.21-alpine

WORKDIR /app

COPY main.go .

RUN go mod init app && go build -o main main.go

EXPOSE 9100

CMD ["./main"]
