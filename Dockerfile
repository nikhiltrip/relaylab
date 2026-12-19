FROM golang:1.26-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ cmd/
COPY internal/ internal/
RUN CGO_ENABLED=0 go build -trimpath -o /bin/relaylab ./cmd/api

FROM scratch
COPY --from=build /bin/relaylab /relaylab
USER 65532:65532
ENTRYPOINT ["/relaylab"]
