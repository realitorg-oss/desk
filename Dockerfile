FROM --platform=$BUILDPLATFORM golang:1.27-bookworm AS build
ARG TARGETARCH
WORKDIR /source
COPY source/server-tunnel-go/ .
RUN CGO_ENABLED=0 GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /desk . && mkdir /state

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /desk /usr/local/bin/desk
# The state, owned by nonroot: a volume mounted there starts with this owner.
COPY --from=build --chown=65532:65532 /state /var/lib/desk
ENV DESK_STATE=/var/lib/desk
EXPOSE 8080 3478/udp
ENTRYPOINT ["/usr/local/bin/desk"]
CMD ["router"]
