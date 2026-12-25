FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/server ./cmd/server

FROM alpine:3
# The directory belongs to app, and so does a new volume that is mounted there.
RUN adduser -D -u 10001 app && install -d -o app -g app /var/lib/granata/media
ENV MEDIA_DIR=/var/lib/granata/media
COPY --from=build /out/server /usr/local/bin/server
USER app
EXPOSE 8080
ENTRYPOINT ["server"]
