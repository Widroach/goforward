# Goforward

Goforward is a lightweight **reverse TCP tunnel**. It exposes a service running on a
restricted/private network (the *client* side) through a publicly reachable machine
(the *server* side) over a single multiplexed connection.

## Motivation

Normal port-forwarding requires an open inbound port on the machine hosting the
service, which is usually impossible behind NAT or a strict firewall. Goforward
reverses the model:

- The **client** (where the real service lives) dials *out* to the server. It opens
  no listening ports, only ephemeral outbound connections.
- The **server** (publicly reachable) accepts that connection and exposes the
  tunneled service on a local port.
- The link is **multiplexed** with [yamux](https://github.com/hashicorp/yamux), so
  many users can hit the forwarded service at once (e.g. several browsers against a
  tunneled HTTP server concurrently).

Inspired by [`chisel`](https://github.com/jpillora/chisel), made because I was bored and wanted to experiment with port forwarding.

## Build

Requires **Go 1.26.5 or newer**.

```bash
git clone https://github.com/widroach/goforward.git
cd goforward
go build -o goforward .
```
## Quick Start

Start the server on the public host (listens for clients on `:1338`, exposes the
tunnel on `:9999`):

```bash
goforward server -p 1338 -t 9999
```

On the private machine, forward the local web server on `127.0.0.1:80` to that server:

```bash
goforward client -i 203.0.113.10 -p 1338 -t 80
```

Now anyone reaching `203.0.113.10:9999` is tunneled through to `127.0.0.1:80` on the
client machine.

Forward a different local service, e.g. an SSH daemon on port 22:

```bash
goforward client -i 203.0.113.10 -p 1338 -t 22
```

## Usage

```
goforward <server|client> [flags]
```

- `server` - runs on the public machine; waits for a client, then exposes the tunnel.
- `client` - runs on the machine hosting the service; connects out to the server.

### Server flags

| Flag | Default   | Description                                              |
|------|-----------|----------------------------------------------------------|
| `-i` | `0.0.0.0` | Address the server listens on for the client connection. |
| `-p` | `1338`    | Port the server listens on for the client connection.    |
| `-t` | `9999`    | Port the forwarded service is exposed on (bound to `0.0.0.0`). |

### Client flags

| Flag | Default      | Description                                         |
|------|--------------|-----------------------------------------------------|
| `-i` | _(required)_ | Address of the remote server to connect to.         |
| `-p` | `1338`       | Port of the remote server.                          |
| `-t` | `80`         | Local target port to forward (`127.0.0.1:<port>`). |

> The client forwards `127.0.0.1:<target port>`; the server makes it reachable at
> `<server-ip>:9999`.

## Contributing

Feel free to fork/clone or submit pull requests.
