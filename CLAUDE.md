# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

ModbusDesktop is a cross-platform (macOS + Windows) Modbus **master/client** debugging tool, built as a [Wails v2](https://wails.io) desktop app: Go backend + SvelteKit (Svelte 5) frontend. It aims for a Modbus Poll–style workflow (connect, register tables, read/write, polling, raw TX/RX frames).

**`PRODUCT_SPEC.md` is the source of truth.** It defines the full MVP scope (function codes 01/02/03/04/05/06/15/16, TCP + RTU serial, polling rules, task/tab model, display modes, persistence, etc.) and an explicit **Non-Goals** list (no slave simulator, no Modbus ASCII, no RTU-over-TCP/UDP, no CSV export, etc.). Read it before implementing any feature and check new work against both the goals and the non-goals.

The current code is mostly **early scaffolding** (Wails Svelte template + a starter task-editor dialog). Most of the spec is not yet implemented — there is no Modbus protocol layer or serial library in `go.mod` yet. Expect to build from the spec, not to extend mature code. Note some scaffolding contradicts the spec (e.g. `task-editor.svelte` offers `RTU_OVER_TCP`/`RTU_OVER_UDP`, which are Non-Goals); prefer the spec.

## Commands

Run from the repo root unless noted:

- `wails dev` — live development with Vite hot reload. Also serves a devtools-connectable instance at http://localhost:34115 where Go methods are callable from the browser.
- `wails build` — production, redistributable package. Output goes to `build/bin/` (gitignored).

Frontend-only (run inside `frontend/`):

- `npm install`, `npm run dev`, `npm run build` — `wails` invokes these automatically via `wails.json`; run directly only when iterating on the frontend in a browser.

There are **no Go or frontend tests yet.** The spec (§28) plans a TCP mock server and an RTU transport abstraction with a mock implementation for integration tests — add tests there when building the protocol layer.

## Architecture

### Go ↔ frontend bridge (the key Wails mechanism)

- `main.go` embeds the built frontend (`//go:embed all:frontend/build`) and runs the Wails app, binding the `App` struct (`Bind: []interface{}{app}`).
- Every **exported method on `App`** (`app.go`) becomes callable from JS. Wails regenerates TypeScript/JS bindings into `frontend/src/lib/wailsjs/go/main/` (path set by `wailsjsdir` in `wails.json`) on each `wails dev`/`build`.
- Frontend calls Go either via the global `window.go.main.App.<Method>()` or by importing from `$lib/wailsjs/go/main/App.js`. Example today: `GetSerialPorts()`.
- To add backend functionality: add an exported method to `App`, then call it from the frontend (regenerated bindings appear after the next `wails dev`/`build`). Per spec §27, the Modbus protocol framing (TCP MBAP, RTU CRC, exception mapping, timeouts, raw-frame logging) is to be implemented **in-house** in Go; only the cross-platform serial access should come from a mature library.

### Frontend (SvelteKit, static, embedded)

- **Svelte 5 runes** (`$state`, `$props`, `$store`) — not legacy Svelte syntax.
- Must build to **static prerendered assets** so Wails can embed them: `adapter-static` (`svelte.config.js`), with `ssr = false` and `prerender = true` in `+layout.js`. Keep it SPA-style; do not add server-side SvelteKit features.
- UI uses **shadcn-svelte** (config in `components.json`) on **Tailwind CSS v4**, with components under `src/lib/components/ui/`. App-level components (`landing.svelte`, `task-editor.svelte`) live in `src/lib/components/`.
- Path aliases: `$lib` → `src/lib`, plus `@/*` → `src/lib/*` (svelte.config.js) and `@/` → `src/lib` (components.json).
- Theme follows system light/dark via `mode-watcher` (`ModeWatcher` in `+layout.svelte`); the spec specifies no manual theme switcher.
- App state is currently a minimal `writable` store in `src/lib/shared.svelte.js`. The spec's multi-task/multi-tab model (each task owns its own connection; persistence of tabs/config/notes but not runtime state) is not built yet.

## Conventions

- Source code comments default to English (per global rules), though existing scaffolding mixes in some Chinese comments/labels — when touching the UI, prefer English-facing strings since the MVP UI is English-only (spec §23).
