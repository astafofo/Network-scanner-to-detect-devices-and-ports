# Network Scanner

A basic network scanner written in Go that can detect devices on your local network and scan for open ports.

## Features

- **Device Discovery**: Automatically discover devices on your local network
- **Port Scanning**: Scan common ports on specific IPs or all discovered devices
- **Concurrent Scanning**: Fast scanning with concurrent goroutines
- **Hostname Resolution**: Attempt to resolve hostnames for discovered devices
- **Service Identification**: Identify common services running on open ports

## Installation

1. Install Go from https://golang.org/dl/
2. Clone or download this project
3. Build the scanner:
   ```bash
   go build -o network-scanner main.go
   ```

## Usage

### Basic Commands

```bash
# Discover devices on your local network (auto-detects network range)
./network-scanner discover

# Discover devices on a specific network
./network-scanner discover 192.168.1.0/24

# Scan ports on a specific IP
./network-scanner scan 192.168.1.1

# Full scan - discover devices and scan their ports
./network-scanner full

# Full scan on specific network
./network-scanner full 192.168.1.0/24
```

### Examples

```bash
# Quick device discovery
./network-scanner discover

# Check what's running on your router
./network-scanner scan 192.168.1.1

# Complete network audit
./network-scanner full
```

## Scanned Ports

The scanner checks these common ports:
- 21 (FTP)
- 22 (SSH)
- 23 (Telnet)
- 25 (SMTP)
- 53 (DNS)
- 80 (HTTP)
- 110 (POP3)
- 143 (IMAP)
- 443 (HTTPS)
- 993 (IMAPS)
- 995 (POP3S)
- 8080 (HTTP-Alt)
- 8443 (HTTPS-Alt)

## Output Examples

### Device Discovery
```
Scanning local network: 192.168.1.0/24
Discovering devices...

Found 5 devices:
========================================
IP: 192.168.1.1      | Hostname: router.local
IP: 192.168.1.100    | Hostname: desktop-pc
IP: 192.168.1.101    | Hostname: laptop
IP: 192.168.1.150    | Hostname: Unknown
IP: 192.168.1.200    | Hostname: printer.local
```

### Port Scan
```
Scanning ports on 192.168.1.1...

Open ports on 192.168.1.1:
========================
Port 80    | HTTP
Port 443   | HTTPS
Port 22    | SSH
```

### Full Scan
```
Scanning local network: 192.168.1.0/24
Performing full network scan with port detection...

Found 3 devices with open ports:
========================================
IP: 192.168.1.1      | Hostname: router.local
  Open ports: 80, 443, 22

IP: 192.168.1.100    | Hostname: desktop-pc
  Open ports: 22, 8080

IP: 192.168.1.101    | Hostname: laptop
  No common ports open
```

## Technical Details

- **Timeout**: 2 seconds for each connection attempt
- **Concurrency**: Scans multiple IPs and ports simultaneously
- **Network Detection**: Automatically detects your local network range
- **Host Discovery**: Uses TCP connection attempts to common ports (80, 443, 22)

## Security Note

This tool is for legitimate network testing and administration purposes only. Always ensure you have permission to scan networks and devices.

## Requirements

- Go 1.21 or higher
- Network connectivity to the target network
- Appropriate permissions for network scanning
