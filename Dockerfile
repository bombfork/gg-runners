FROM golang:1.24.2 AS build

WORKDIR /go/src/app
COPY . .

RUN go mod download
RUN CGO_ENABLED=0 go build -C cmd -o /go/bin/gg-runners

FROM gcr.io/distroless/static-debian12
COPY --from=build /go/bin/gg-runners /
CMD ["/gg-runners"]
