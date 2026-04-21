FROM golang:1.25

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -o /usr/local/bin/schedule_service ./cmd/schedule_service
RUN CGO_ENABLED=0 go build -o /usr/local/bin/migrate ./cmd/migrate
RUN CGO_ENABLED=0 go build -o /usr/local/bin/slots ./cmd/slots

RUN chmod 755 /usr/local/bin/schedule_service /usr/local/bin/migrate /usr/local/bin/slots

EXPOSE 8080

ENTRYPOINT ["/usr/local/bin/schedule_service"]
