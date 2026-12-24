FROM golang:1.27.5-alpine@sha256:116c17d8c68fa18fe4d06e6701246279c4640780f2b45d91282fa33b3bc8e3b1
COPY . /src
WORKDIR /src
RUN apk add make git
RUN make

FROM debian:stable-20261218@sha256:ff3b1776d1a6a29b419a61ce259cbdfbaf39bf72f4341127efe214cf96d16dbf
RUN apt-get update --yes && \
    apt-get install --no-install-recommends --yes git ca-certificates && \
    rm -rf /var/lib/apt/lists/*
COPY --from=0 /src/pint /usr/local/bin/pint
WORKDIR /code
CMD ["/usr/local/bin/pint"]
