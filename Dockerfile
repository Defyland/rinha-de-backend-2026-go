FROM --platform=$BUILDPLATFORM golang:1.22-alpine AS build

WORKDIR /src

COPY go.mod ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /out/rinha ./cmd/rinha

FROM --platform=linux/amd64 gcr.io/distroless/static-debian12:nonroot

WORKDIR /app

COPY --from=build /out/rinha /app/rinha
COPY resources/study /app/resources/study

EXPOSE 9999

ENTRYPOINT ["/app/rinha"]
