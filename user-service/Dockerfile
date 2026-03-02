FROM golang:1.21-alpine

WORKDIR /app

COPY main.go .

RUN go mod init app && go build -o main main.go

RUN mkdir -p /var/log/app && chmod 777 /var/log/app

EXPOSE 3000

CMD ["./main"]
