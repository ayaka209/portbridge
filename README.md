# tsnet-portable

A minimal portable tsnet node. It joins your tailnet and forwards tailnet TCP ports to services running on this machine, so other tailnet devices can reach them. It is not an exit node.

## Build

```sh
go mod tidy
go build -trimpath -ldflags="-s -w" -o tsnet-portable .
```

Cross-compile for Windows:

```sh
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o tsnet-portable.exe .
```

## Run

First run, with an auth key from the Tailscale admin console:

```sh
TS_AUTHKEY=tskey-auth-xxxx ./tsnet-portable -hostname mybox -forward 80=127.0.0.1:3000
```

Without an auth key, the program prints a login URL to open in a browser.

Later runs reuse the state in `tsnet-state/` next to the binary:

```sh
./tsnet-portable -hostname mybox -forward 80=127.0.0.1:3000 -forward 2222=127.0.0.1:22
```

From another device on your tailnet, `http://mybox/` reaches the local service on port 3000.

To move it to another machine, copy the binary and the `tsnet-state/` folder together. Do not run the same state on two machines at once.

## Flags

- `-forward TAILNET_PORT=HOST:PORT`: forward a tailnet TCP port to a local target, repeatable
- `-hostname`: machine name in the tailnet, default `tsnet-portable`
- `-state`: state directory, default `tsnet-state/` next to the binary
- `TS_AUTHKEY` env var: auth key for the first join

## Windows 7 build (win7 branch)

Go 1.21 and later do not run on Windows 7. This branch pins tailscale v1.46.0 and builds with Go 1.20.14:

```sh
GOTOOLCHAIN=go1.20.14 GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o tsnet-portable-win7-amd64.exe .
```
