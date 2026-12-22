# syntax=docker/dockerfile:1
FROM docker.io/library/node@sha256:0a86784c21bbebb1d901d01fcfb06659da580c0d7e81a712d93e4fa2fb3a89f0 AS ui
WORKDIR /ui
COPY frontend/package*.json ./
RUN npm ci --ignore-scripts --no-audit --no-fund
COPY frontend/ ./
RUN npm run build

FROM docker.io/library/golang@sha256:73ccbb50bd7aee45389a12248d61e76f144a841429551fd6208201b535b09868 AS build
ENV CGO_ENABLED=0 GOTOOLCHAIN=local
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download && go mod verify
COPY backend/ ./
COPY --from=ui /ui/dist/ internal/web/public/
RUN go test ./... && go vet ./... && go build -trimpath -ldflags="-s -w" -o /WatchYourLAN ./cmd/WatchYourLAN

FROM docker.io/library/alpine@sha256:f59abe656b692d901e184be3445e084786602108599d2a51d229c0f5a48c71bf AS scanner
RUN apk upgrade --no-cache && apk add --no-cache arp-scan && \
    mkdir -p /rootfs/lib /rootfs/usr/bin /rootfs/usr/share/arp-scan /rootfs/etc/arp-scan /rootfs/etc/ssl/certs && \
    cp /lib/ld-musl-*.so.1 /rootfs/lib/ && \
    cp -L /usr/lib/libpcap.so.1 /rootfs/lib/ && \
    cp /usr/bin/arp-scan /rootfs/usr/bin/ && \
    cp /etc/arp-scan/mac-vendor.txt /rootfs/etc/arp-scan/ && \
    cp /etc/ssl/certs/ca-certificates.crt /rootfs/etc/ssl/certs/
# Keep the scanner's longer MA-M/MA-S prefixes, refresh MA-L from IEEE.
RUN wget -q -O /tmp/oui https://standards-oui.ieee.org/oui/oui.txt && \
    awk 'NR==FNR {if (length($1)>6 && $1 ~ /^[0-9A-F]+$/) print; next} \
         $2=="(hex)" {gsub(/-/, "", $1); sub(/^[^ ]+ +\(hex\)[[:space:]]+/, $1 "\t"); sub(/\r$/, ""); print; n++} \
         END {if(n<30000) exit 1}' /usr/share/arp-scan/ieee-oui.txt /tmp/oui > /rootfs/usr/share/arp-scan/ieee-oui.txt

FROM scratch
COPY --from=scanner /rootfs/ /
COPY --from=build /WatchYourLAN /WatchYourLAN
ENV PATH=/usr/bin
USER 10001:10001
EXPOSE 8840
ENTRYPOINT ["/WatchYourLAN"]
