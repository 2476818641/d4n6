# d4n6 - IPv6 to IPv4 Port Forwarder

A lightweight cross-platform tool that forwards connections from IPv6 to IPv4 addresses.

## Features

- Cross-platform support (Windows, Linux)
- Lightweight single binary
- Graceful shutdown support
- Real-time connection logging

## Building from Source

```bash
go build -o d4n6 main.go
```

## Usage

```bash
# Basic usage (forward IPv6 port 8080 to IPv4 127.0.0.1:80)
d4n6

# Custom ports
d4n6 -v6-port 8080 -v4-addr 192.168.1.100 -v4-port 3000

# Show version
d4n6 --version
```

## Options

```
  -v6-addr string
        IPv6 listen address (default "[::]")
  -v6-port int
        IPv6 listen port (default 8080)
  -v4-addr string
        IPv4 target address (default "127.0.0.1")
  -v4-port int
        IPv4 target port (default 80)
  -version
        Show version and exit
```

## Binary Downloads

- Windows: `d4n6.exe`
- Linux (amd64): `d4n6-linux-amd64`

## License

MIT License