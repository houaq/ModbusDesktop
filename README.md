<p align="center">
  <img src="docs/Modbus_Desktop.svg" alt="Modbus Desktop" width="260" />
</p>

<p align="center">
  A cross-platform Modbus master debugging tool for field engineers and device developers.
</p>

<p align="center">
  <a href="https://github.com/houaq/ModbusDesktop/releases"><img alt="GitHub release" src="https://img.shields.io/github/v/release/houaq/ModbusDesktop?style=flat-square"></a>
  <img alt="Platform" src="https://img.shields.io/badge/platform-macOS%20%7C%20Windows-blue?style=flat-square">
  <a href="LICENSE"><img alt="License" src="https://img.shields.io/badge/license-MIT-green?style=flat-square"></a>
  <img alt="Go" src="https://img.shields.io/badge/Go-1.22+-00ADD8?style=flat-square&logo=go">
</p>

<p align="center">
  <img src="docs/ScreenShot.png" alt="Modbus Desktop Screenshot" width="720" />
</p>

---

## Overview

Modbus Desktop is a **Modbus master/client** debugging tool inspired by the Modbus Poll workflow. It lets you connect to real PLCs, meters, controllers, and gateways over TCP or RTU serial, read and write registers and coils, run continuous polling, and inspect raw communication frames — all in a clean, tabbed interface.

Built with [Wails](https://wails.io) (Go backend + SvelteKit frontend), it runs as a native desktop application on macOS and Windows.

## Features

### Protocols
- **Modbus TCP** — persistent long connection, configurable host/port/unit ID/timeout
- **Modbus RTU Serial** — baud rate, data bits, parity, stop bits; serial ports auto-listed with manual entry fallback

### Function Codes
| FC | Operation |
|----|-----------|
| 01 | Read Coils |
| 02 | Read Discrete Inputs |
| 03 | Read Holding Registers |
| 04 | Read Input Registers |
| 05 | Write Single Coil |
| 06 | Write Single Register |
| 15 | Write Multiple Coils |
| 16 | Write Multiple Registers |

### Multi-Task Tabs
- Each tab has its own independent connection, register table, and polling state
- Multiple tabs can poll simultaneously
- Tab configuration (connection, address range, display mode, notes) is saved and restored on restart

### Data Display
- **Register formats**: UInt16, Int16, Hex, Binary, UInt32, Int32, Float32
- **32-bit byte order**: ABCD, BADC, CDAB, DCBA
- **Coil/Discrete display**: ON / OFF per address
- **Per-row notes**: editable aliases saved with the task

### Read & Poll
- **Read Once** or **continuous polling** at configurable intervals (min 100 ms, default 1000 ms)
- Requests never overlap — if a response is still pending, the next poll cycle is skipped
- Stale-data indicator when a read fails; previously read values are preserved
- Connection errors stop polling; no silent auto-reconnect

### Write
- Write confirmation dialog showing unit ID, function code, protocol address, reference address, and value
- Single and multi-row writes with readback after a successful response
- 32-bit typed write (UInt32 / Int32 / Float32) via FC 16

### Communication Log
- Per-task log panel with TX / RX raw hex frames (MBAP+PDU for TCP; full ADU with CRC for RTU)
- Direction labels: TX, RX, INFO, ERROR
- Modbus exception codes with standard names (e.g. `Exception 02 Illegal Data Address`)
- Log modes: *Requests + Errors* (default) or *Errors Only*
- Capped at 1000 entries per task

### Status & Statistics
- Per-task connection state, last result, last RTT, last success time
- Request / success / error / timeout counters with a Reset Stats action

### UI
- System light/dark theme (follows OS appearance, no manual toggle)
- Address column shows both 0-based protocol address and traditional 5-digit reference (40001, etc.)
- Clipboard copy of selected rows as TSV

## Installation

### Download a pre-built release

Head to the [Releases](https://github.com/houaq/ModbusDesktop/releases) page and download the package for your OS:

| OS | File |
|----|------|
| macOS | `ModbusDesktop.dmg` |
| Windows | `ModbusDesktop-installer.exe` |

### Build from source

**Prerequisites**

- [Go 1.22+](https://go.dev/dl/)
- [Node.js 18+](https://nodejs.org/)
- [Wails CLI v2](https://wails.io/docs/gettingstarted/installation)

```bash
# Install Wails CLI (once)
go install github.com/wailsapp/wails/v2/cmd/wails@latest

# Clone and build
git clone https://github.com/houaq/ModbusDesktop.git
cd ModbusDesktop
wails build
```

The redistributable output lands in `build/bin/`.

## Development

```bash
# Live development with Vite hot reload
wails dev
```

The Go backend is also reachable at `http://localhost:34115` for browser-based devtools access.

Frontend-only iteration (inside `frontend/`):

```bash
npm install
npm run dev
```

## Tech Stack

| Layer | Technology |
|-------|-----------|
| Desktop shell | [Wails v2](https://wails.io) |
| Backend | Go — in-house Modbus TCP/RTU protocol layer |
| Serial port | [go.bug.st/serial](https://github.com/bugst/go-serial) |
| Frontend | SvelteKit (Svelte 5 runes, static adapter) |
| UI components | shadcn-svelte + Tailwind CSS v4 |

## License

MIT License. See [LICENSE](LICENSE) for details.
