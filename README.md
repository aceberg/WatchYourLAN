# WatchYourLAN-hardened

A single-admin fork of [WatchYourLAN 2.1.4](https://github.com/aceberg/WatchYourLAN/tree/2.1.4)
for answering one question: **What was that unfamiliar device on my LAN three days ago?**

An arpwatch email with a MAC address and a vendor often isn't enough. By the
time you investigate, the device may be gone. This fork keeps an inventory
you can search, name and mark as known, plus a timeline of observed IPs and
online status. Email is for new devices, not every reconnect.

The trade-off is timing. WatchYourLAN actively polls the local IPv4 network
with ARP. A device that comes and goes between scans can be missed. It isn't
a passive listener or an intrusion detection system.

## Why this fork exists

The scanner needs access to raw packets on the LAN. That makes it a poor
place to run features we don't use. Our rule for the **ponytail pass** was
to keep the smallest set of moving parts that answers the question above.

| Decision | Why |
| --- | --- |
| Keep `arp-scan` and run it with fixed arguments | It already handles discovery and vendor lookup. We don't need a second ARP implementation or a browser that can change scanner arguments. |
| Add directed mDNS in Go | Many home devices advertise a name but have no reverse DNS record. No Avahi daemon, multicast listener or router credentials required. |
| Keep SQLite and Prometheus; remove PostgreSQL and InfluxDB | One writer and one volume suffice. Prometheus scrapes current state; SQLite holds the history. |
| Render pages with Go’s `html/template` and embed our own CSS and JavaScript | The UI no longer needs Node, npm, TypeScript, Vite, SolidJS, Bootstrap or a CDN. There's no separate frontend build or package install step. |
| Replace Gin, Swagger and Viper with Go's HTTP server and environment settings | Device labels belong in the UI. Server settings and credentials belong to the deployment. There is no configuration API to leak them. |
| Replace Shoutrrr with SMTP over verified TLS | One delivery path covers our email use case. Other notification transports are intentionally unsupported. |
| Drop Wake-on-LAN and port checks | Recording a device doesn't require waking it or probing its services. |
| Ship one Linux container instead of native packages and install scripts | One build and release path to test and maintain. |

### What “hardened” means here

- The final image starts from `scratch`. There's no shell or package manager.
  It runs as UID/GID 10001 with a read-only root filesystem and one writable
  data mount.
- The scanner needs `NET_RAW`, **not** `NET_ADMIN`. It can send and receive raw
  packets but doesn't need to change host routes or firewall rules. This is
  still sensitive access: the web server and scanner share that capability.
  The scanner child gets a minimal environment without the server's secrets.
- The server defaults to loopback and requires authentication for the UI,
  API and metrics. Device edits use PATCH and deletions use DELETE. Go's
  cross-origin request protection guards writes. There are no state-changing GET routes.
- Failed scanner commands or malformed rows abort the scan instead of marking
  every device offline. Inventory and history updates commit together. A
  successful scan with no replies still counts as an empty network.

## How a device gets a name

A saved name wins. Otherwise, try reverse DNS, then ask the discovered
address directly on UDP 5353 for its reverse PTR and advertised services.
Some devices, including ESPHome nodes, answer service queries but omit the
reverse PTR. In that case, accept a `.local` name only if the returned IPv4
address matches the peer.

Lookups run in batches of at most eight concurrent devices, outside the
database transaction. Unnamed online devices get another chance every
15 minutes. A manual edit made during lookup wins. Names are hints, not
proof of identity: a device can supply its own name, and a randomized MAC
can make a returning device look new.

## Run on Linux

Build with Docker or Podman. Use a runtime that can grant `NET_RAW` in the
LAN's network namespace. Rootless Podman on a private bridge can test discovery
between containers, but it doesn't grant raw socket access on the host LAN.

```sh
podman build -t watchyourlan .
# Export WYL_PASSWORD from your secret manager first.
podman run --rm --network host --read-only --cap-drop ALL --cap-add NET_RAW \
  --security-opt no-new-privileges -e IFACES=eth0 -e WYL_PASSWORD \
  -v watchyourlan-data:/data:U watchyourlan
```

Use the interface attached to your LAN. Only use Podman's `:U` with a dedicated
volume: it changes ownership. For Kubernetes, pre-create a directory writable
by UID/GID 10001. The process needs NET_RAW preserved when it launches
arp-scan. It does not need NET_ADMIN, host PID access or a service account.

Open http://127.0.0.1:8840 as **admin**. Use the same credentials for `/metrics`. Keep the default loopback bind and use a tunnel for remote access.
Basic authentication does not encrypt traffic. Don't expose this port directly on a LAN.
With host networking, loopback belongs to the node, not just this container.

## Configuration

| Environment | Meaning |
| --- | --- |
| WYL_PASSWORD | Required, at least 16 bytes. Use a random secret. |
| IFACES | Required, space-separated interface names. |
| HOST / PORT | Default 127.0.0.1 / 8840. |
| TIMEOUT | Seconds between scan starts, default 60. Scans never overlap. |
| TRIM_HIST | History retention in hours, default 8760. Inventory is retained. |
| TZ | Timezone for display and history, default UTC. |
| SMTP_HOST | Unset disables mail. Otherwise use implicit TLS on port 465 with certificate verification. |
| SMTP_USER / SMTP_PASSWORD | Required when mail is enabled. |
| MAIL_FROM / MAIL_TO | Single sender and recipient addresses, required when mail is enabled. |

Start without SMTP to establish a baseline. Then restart with the same volume
and SMTP enabled. Only newly inserted MACs trigger delivery. Failed mail is logged,
not queued for retry. Marking a device as unknown does not send another email.
Deleting it from inventory makes it new again on the next sighting.

## Storage and backups

SQLite lives at `/data/WatchYourLAN/scan.db` by default. Use SQLite's backup API
or stop the writer before copying the database. Test restoring the backup.
History stores one row per device per successful scan, including offline devices.
At 60 seconds, 40 devices produce about 21 million rows per year. Size the
volume accordingly or shorten retention.

## Moving from upstream

This isn't a drop-in upgrade. Back up the original data and start with a
separate volume. The server doesn't read `config_v2.yaml` or use
`SHOUTRRR_URL`. Leaving old config files on a mounted volume can put plaintext
credentials into backups. Replace them with the environment settings above.

Update scripts that used the old API. The browser now uses same-origin
requests. Prometheus needs authentication for `/metrics`; the
`watch_your_lan_up` gauge is rebuilt from the current inventory on each scrape
so renamed and removed devices don't leave stale label sets in the exporter.

## Development

Use Go 1.27.5. From the repo root:

```sh
cd backend
export CGO_ENABLED=0
go test ./...
go vet ./...
go build -o /tmp/WatchYourLAN ./cmd/WatchYourLAN
```

The [web package](backend/internal/web) renders inventory and history from
SQLite. The browser can display both without JavaScript. A local script handles
filters, sorting, edits, deletion and automatic refresh. The content security
policy disallows inline scripts and styles. Rebuild the Go binary after editing
the template, CSS or JavaScript.

Removing the frontend toolchain eliminates a build-time dependency tree, not a
runtime service: the old image already shipped without Node. The build still
depends on Go modules, Alpine packages and the IEEE registry.

The [Dockerfile](Dockerfile) runs Go tests and vet. It
copies only the server, `arp-scan`, musl, libpcap, vendor files and TLS roots
into the runtime image. Go embeds timezone data. The build refreshes IEEE
MA-L vendor names and retains the scanner's more specific MA-M and MA-S
prefixes. There is no runtime vendor download.

The [image workflow](.github/workflows/image.yml) builds pull requests without
registry write permission. Only a manual run on `main` publishes to GHCR,
tagged by commit SHA. Base images are pinned, but Alpine packages and IEEE
data can change between builds. Deploy by the digest from the push output.
