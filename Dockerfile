FROM golang:1.25.3-alpine AS build
WORKDIR /app
RUN apk add --no-cache make
COPY go.mod ./
COPY go.sum ./
COPY Makefile ./
COPY docs ./docs
COPY db ./db
COPY internal ./internal
COPY main.go ./
RUN go mod download
RUN go build -o /bin/titanbay .

FROM alpine:3.20
WORKDIR /app
RUN addgroup -S app && adduser -S app -G app
COPY --from=build /bin/titanbay /app/titanbay
COPY db /app/db
COPY docs /app/docs
EXPOSE 8080
USER app
CMD ["/app/titanbay"]
