# portbridge

One portable binary that joins a Tailscale tailnet and/or a ZeroTier network and forwards TCP ports from that network to services on this machine. Other devices on the network can then reach your local services.

It is not an exit node and does not route your traffic. It only forwards the TCP ports you list.

## How it works

- Tailnet side uses [tsnet](https://pkg.go.dev/tailscale.com/tsnet), so no Tailscale client is installed.
- ZeroTier side uses the [libzt](https://github.com/zerotier/libzt) SDK, so no ZeroTier client or TUN driver is installed.
- Both run inside the same process. Each `-ts-forward` or `-zt-forward` rule listens on that network and proxies connections to a local target.

## Requirements

- Go 1.27 or later
- CMake, a C++ toolchain, and git (only for building libzt)
- macOS or Linux for the ZeroTier part (see Limitations)

## Build

Build the ZeroTier SDK once. This clones libzt at a pinned commit and places the static library under `third_party/libzt`:

```sh
./scripts/build-libzt.sh
```

Then build the binary:

```sh
go build -trimpath -ldflags="-s -w" -o dist/portbridge .
```

## Usage

Tailnet only. The first run needs an auth key from the Tailscale admin console:

```sh
TS_AUTHKEY=tskey-auth-xxxx ./dist/portbridge -hostname mybox -ts-forward 80=127.0.0.1:3000
```

ZeroTier only. Approve the node in the ZeroTier controller when it appears:

```sh
./dist/portbridge -zt-network 8056c2e21c000001 -zt-forward 80=127.0.0.1:3000
```

Both at once:

```sh
TS_AUTHKEY=tskey-auth-xxxx ./dist/portbridge -hostname mybox \
  -ts-forward 80=127.0.0.1:3000 -ts-forward 22=127.0.0.1:22 \
  -zt-network 8056c2e21c000001 -zt-forward 8080=127.0.0.1:8080
```

Then, from another device on the same network, `http://mybox/` reaches port 3000 on this machine.

## Flags

- `-ts-forward TAILNET_PORT=HOST:PORT`: forward a tailnet TCP port to a local target. Repeatable.
- `-zt-network ID`: ZeroTier network ID, 16 hex digits.
- `-zt-forward ZT_PORT=HOST:PORT`: forward a ZeroTier TCP port to a local target. Repeatable. Requires `-zt-network`.
- `-hostname NAME`: machine name in the tailnet. Default `portbridge`.
- `-state DIR`: state directory. Default `portbridge-state/` next to the binary.
- `TS_AUTHKEY`: Tailscale auth key, used on the first join only.

State for each network is kept under `-state`. To move the program to another machine, copy the binary and the state directory together. Do not run the same state on two machines at once.

## Limitations

- Only TCP is forwarded.
- The ZeroTier part is not yet built for Windows. The tailnet-only Windows 7 build lives on the `win7` branch.
- Windows 7 needs Go 1.20 or earlier, which pins an older tailscale version.
- ZeroTier forwarding has not been tested against a live network yet.

## License

portbridge is MIT licensed. See [LICENSE](LICENSE).

Third-party components keep their own licenses. [NOTICE](NOTICE) lists them, and full texts are in [LICENSES](LICENSES/). The ZeroTier SDK (libzt) is under the Business Source License 1.1 upstream. Its Change Date has passed, so it is used under the Apache License 2.0.
