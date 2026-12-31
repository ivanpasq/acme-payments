FROM --platform=$BUILDPLATFORM golang:1-alpine AS build
ARG TARGETOS TARGETARCH VERSION=dev
WORKDIR /src
COPY go.mod *.go ./
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -ldflags "-s -w -X main.version=${VERSION}" -o /payments .

FROM gcr.io/distroless/static:nonroot
COPY --from=build /payments /payments
EXPOSE 8080
USER nonroot
ENTRYPOINT ["/payments"]
