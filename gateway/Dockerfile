FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod ./
COPY gateway ./gateway
RUN CGO_ENABLED=0 go build -o /gateway ./gateway

FROM gcr.io/distroless/static
COPY --from=build /gateway /gateway
ENTRYPOINT ["/gateway"]
