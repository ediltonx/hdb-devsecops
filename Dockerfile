
FROM golang:1.22
WORKDIR /app
COPY main.go .
RUN go build -o app main.go
5 / 11README.md
2026-05-07
EXPOSE 8081
CMD [./app]

