FROM golang:1.27.5-alpine3.24 AS builder

WORKDIR /src

COPY go.mod go.sun ./

RUN go mod download

#RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o /go/src/github.com/jcostabe/go-demo/main

ARG TARGETOS TARGETARCH

RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-w -s" -o /out/main .

FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=builder /app/main /app/main

EXPOSE 8080

ENTRYPOINT [ "/app/main" ]  