FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /out/keelson ./cmd/keelson

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/keelson /usr/local/bin/keelson
USER nonroot:nonroot
EXPOSE 8775
ENTRYPOINT ["/usr/local/bin/keelson"]
CMD ["serve", "-demo", "-addr", "0.0.0.0:8775", "-listen-any"]
