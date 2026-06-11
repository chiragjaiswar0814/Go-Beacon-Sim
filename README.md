# Go-Beacon-Sim (Asynchronous Protocol Emulator)

A distributed state polling agent designed to test corporate egress filtering and telemetry patterns.

## Overview

GoBeacon is a multi-component network agent that mimics the scheduling patterns of advanced persistence frameworks. It uses asynchronous connections to pull localized instructions from a mock local administration point.

## Features

- **Adaptive Jitter Engine**: Implements randomized polling delays with configurable jitter percentages to simulate manual interactions
- **Malleable Traffic Profiler**: Crafts custom HTTP headers with encoded metadata (base64 encoding in Cookie/X-Requested-With headers)
- **Command Marshalling**: Parses local system operational profiles (uptime, user context) into structured transmission format

## Project Structure

```
go-beacon-sim/
├── cmd/
│   ├── beacon/          # Main beacon agent
│   └── server/          # Mock C2 server
├── internal/
│   ├── jitter/          # Adaptive jitter engine
│   ├── profile/         # Traffic profiler
│   ├── marshal/         # Command marshalling
│   └── system/          # System information gathering
├── config/
│   └── beacon.yaml      # Configuration file
└── README.md
```

## Usage

### Running the Beacon Agent

```bash
go run cmd/beacon/main.go -config config/beacon.yaml
```

### Running the Mock C2 Server

```bash
go run cmd/server/main.go -port 8443
```

## Configuration

Edit `config/beacon.yaml` to customize:
- Base polling interval
- Jitter percentage
- Target C2 endpoint
- Custom headers

## Legal Notice

This tool is intended for authorized security testing and research purposes only. Ensure you have proper authorization before using this tool in any network environment.
