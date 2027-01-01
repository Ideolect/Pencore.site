FROM golang:1.27.5-bookworm@sha256:d4287285014a0f2664e06158c254c19ac707abbdc2120e66cf6a5b6b6d29ed8f AS build
WORKDIR /src
COPY go.mod main.go ./
COPY web web
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /door .

FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
COPY --chmod=0555 pencore /usr/local/bin/pencore
COPY --from=build /door /usr/local/bin/door
COPY sample /sample
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/door"]
