FROM golang:1.22.12 AS build

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY main.go ./
COPY pkg ./pkg
RUN CGO_ENABLED=0 go build -o /todo .

FROM alpine:3.21
WORKDIR /app
COPY --from=build /todo ./todo
COPY web ./web
EXPOSE 7540
CMD ["./todo"]
