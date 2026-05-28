FROM golang:1.22
WORKDIR /app
COPY main.go .
RUN go build -o app main.go
EXPOSE 8081
CMD [./app]

