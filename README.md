# netprobe

**A Linux Network Diagnostics CLI written in Go.**

NetProbe is lightweight command-line utility designed to inpsect network configuration and diagnose connectivity issues on Linux Systems.

The project aims to provide engineers with a simple way to investigate network interfaces, DNS resolution and network statistics directly from terminal

## Motivation

Understanding network behavior on Linux often requires switching between multiple tools and inspecting different system interfaces

NetProbe aims to bring these diagnostics together into a single consistent command lines interface while exploring Linux Networking fundamentals and Go systems programming.

## Planned Features 

- [ ] **Network Interfaces:** Inspect interfaces, IP addresses, and MTU.
- [ ] **DNS Diagnostics:** Resolve domain names and measure lookup latency.
- [ ] **TCP Connectivity:** Test connectivity to remote endpoints and measure connection latency.
- [ ] **Routing Information:** Inspect linux routing tables.
- [ ] **Network Statics:** Display network interfaces counters.
- [ ] **Connectivity Diganostics:** Run multiple checks together.

## Example usage

The following commands represent the planned interface and are not implemented yet.

```bash
netprobe interfaces
netprobe dns google.com
netprobe tcp google.com:443
netprobe routes
netprobe stats
netprobe diagnose google.com
```

## Technology
- Go
- Linux networking interfaces
- Linux `/proc` and `/sys` filesystems
- Go concurrency primitives
- Linux Netlink (planned)

## Project Structure

```text
netprobe/
├── cmd/
│   └── netprobe/
├── internal/
│   ├── network/
│   ├── dns/
│   ├── tcp/
│   └── diagnostics/
├── docs/
├── .github/
│   └── workflows/
├── go.mod
├── README.md
├── LICENSE
└── .gitignore
```


## Development

Clone the repository:

```bash
git clone https://github.com/YOUR_GITHUB_USERNAME/netprobe.git
cd netprobe
```

Build the project:

```bash
go build ./...
```

Run tests:

```bash
go test ./...
```


## Design Goals

- Follow idiomatic Go practices
- Keep the codebase modular and testable.
- Minimize external dependencies.
- Provide meaningful diagnostics and error messages.
- Prefer Linux-native interfaces where appropriate
- Build a deeper understanding of Linux Networking and systems programming.

## Project Status

Early development. Features are being implemented incrementally.

## License
MIT
