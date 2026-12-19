FROM --platform=$BUILDPLATFORM golang:1.24-alpine@sha256:8bee1901f1e530bfb4a7850aa7a479d17ae3a18beb6e09064ed54cfd245b7191 AS compiler
ARG TARGETARCH
ARG FLEET_COMMIT
WORKDIR /src
COPY service.go fixture.txt ./
RUN test "${#FLEET_COMMIT}" -eq 40 && CGO_ENABLED=0 GOOS=linux GOARCH="$TARGETARCH" go build -trimpath -ldflags="-s -w -X main.revision=$FLEET_COMMIT" -o /out/service service.go

FROM scratch
COPY --from=compiler /out/service /service
ENTRYPOINT ["/service"]
