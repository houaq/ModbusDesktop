# ModbusDesktop Product Spec

## 1. Product Positioning

ModbusDesktop is a cross-platform Modbus master debugging tool built with Go and Wails.

The MVP targets field debugging and automation engineers first, while also preserving key needs for device developers. The product should feel close to Modbus Poll in workflow: fast connection setup, clear register tables, explicit read/write operations, polling, and raw communication visibility.

## 2. Target Users

Primary user:

- Field debugging / automation engineer who needs to connect to real PLCs, meters, controllers, gateways, and other Modbus devices.

Secondary user:

- Device developer who needs to validate a device's Modbus implementation, inspect raw frames, test boundary addresses, and confirm exception behavior.

## 3. MVP Goals

The MVP should provide a stable Modbus master/client workflow:

- Connect to Modbus TCP devices.
- Connect to Modbus RTU serial devices.
- Read coils, discrete inputs, holding registers, and input registers.
- Write coils and holding registers.
- Poll a register/coil range at a fixed interval.
- Display raw TX/RX frames.
- Display Modbus exception codes with standard names.
- Save and restore recent task tabs automatically.

## 4. Non-Goals

The MVP will not include:

- Modbus slave/server simulator.
- Modbus ASCII.
- RTU over TCP.
- Raw hexadecimal request sender.
- Device identification function `43/14 Read Device Identification`.
- Advanced function codes such as `22 Mask Write Register` or `23 Read/Write Multiple Registers`.
- Full protocol field-level frame decoder.
- Project files such as `.modbusproj`.
- Import/export.
- CSV export.
- User settings page.
- Manual theme switcher.
- Shortcut customization.
- Full variable table with per-row data type, unit, scale, or offset.
- Automatic request splitting for large ranges.
- Automatic reconnect.
- Failure backoff.
- Diagnostic suggestions.

## 5. Supported Protocols

### 5.1 Modbus TCP

MVP supports Modbus TCP client mode only.

Connection fields:

- `Host`
- `Port`, default `502`
- `Unit ID`, default `1`, range `0-255`
- `Timeout`, default `1000 ms`

Connection behavior:

- TCP uses long connections.
- `Connect` opens the TCP socket.
- `Disconnect` closes the socket.
- Read, write, and polling operations require an explicit connected state.
- `Read Once` and `Start Poll` must not auto-connect.

### 5.2 Modbus RTU Serial

MVP supports Modbus RTU master mode over serial ports.

Connection fields:

- `Port`
- `Baud Rate`, default `9600`
- `Data Bits`, default `8`
- `Parity`, default `None`
- `Stop Bits`, default `1`
- `Timeout`, default `1000 ms`
- `Unit ID`, default `1`, range `1-247`

Port behavior:

- The port selector should list available ports.
- The user must also be able to manually enter a port path/name.

MVP does not support:

- RTS/DTR controls.
- RS485 direction controls.
- Configurable inter-frame delay.

## 6. Function Codes

MVP supports:

- `01 Read Coils`
- `02 Read Discrete Inputs`
- `03 Read Holding Registers`
- `04 Read Input Registers`
- `05 Write Single Coil`
- `06 Write Single Register`
- `15 Write Multiple Coils`
- `16 Write Multiple Registers`

Read-only tables:

- `Discrete Inputs`
- `Input Registers`

Writable tables:

- `Coils`
- `Holding Registers`

## 7. Task Model

The application uses a multi-task, multi-tab model.

One task tab contains:

- One connection configuration.
- One function code / table type.
- One start address.
- One quantity.
- One polling interval.
- One data display mode.
- One log mode.
- One task name.

Each task owns its connection. MVP does not introduce a global connection pool.

Rules:

- Multiple tasks may exist at the same time.
- Multiple tasks may poll simultaneously.
- The same serial port can only be occupied by one task at a time.
- TCP tasks may each open their own long connection.
- Closing a task disconnects its connection.

## 8. Task Naming

MVP supports automatic names and manual renaming.

Default examples:

- `192.168.1.10 HR 0-9`
- `COM3 HR 0-9`
- `192.168.1.10 Coil 0-15`

Rules:

- The user can edit the task `Name`.
- If the user has not manually renamed a task, changing connection/table/address settings may update the generated name.
- If the user has manually renamed a task, the name must not be overwritten automatically.

## 9. Address Model

MVP uses 0-based protocol addresses for input.

Rules:

- `Start Address` input is always the PDU/protocol address.
- Reference addresses are displayed for user clarity.
- The application does not support 1-based/reference address input switching in MVP.

Table display:

- `Address`: protocol address, for example `0`, `1`, `2`.
- `Reference`: traditional reference address, for example `40001`, `40002`.

Reference prefixes:

- Coils: `00001` range.
- Discrete Inputs: `10001` range.
- Input Registers: `30001` range.
- Holding Registers: `40001` range.

Saved task data stores protocol addresses, not reference addresses.

## 10. Range Limits

MVP uses single-request Modbus limits and does not split large ranges automatically.

Read limits:

- Coils: `1-2000`
- Discrete Inputs: `1-2000`
- Holding Registers: `1-125`
- Input Registers: `1-125`

Write limits:

- Multiple Coils: up to `1968`
- Multiple Registers: up to `123`

## 11. Data Display

### 11.1 Register Display Modes

Holding Register and Input Register tables support:

- `UInt16`
- `Int16`
- `Hex`
- `Binary`
- `UInt32`
- `Int32`
- `Float32`

MVP does not support:

- `UInt64`
- `Int64`
- `Float64`
- Scale/offset formulas
- Per-row data type configuration

### 11.2 32-bit Byte Order

32-bit display modes support task-level byte order:

- `ABCD`
- `BADC`
- `CDAB`
- `DCBA`

Rules:

- Default byte order is `ABCD`.
- The byte order is saved with the task.
- Read display and typed write use the same task-level byte order.
- The write dialog must not provide a separate temporary byte-order override.
- Arbitrary byte permutations are not supported.

### 11.3 32-bit Row Model

For `UInt32`, `Int32`, and `Float32` display modes:

- Two 16-bit registers are merged into one displayed row.
- `Address` displays a range, for example `0-1`.
- `Reference` displays a range, for example `40001-40002`.
- Raw values display both underlying `UInt16` values.
- `Display` shows the combined typed value.
- `Note` uses the note from the starting address.
- If the final register is incomplete, the row is shown as incomplete and cannot be typed-written.

### 11.4 Coil and Discrete Input Display

Coil and Discrete Input tables display one row per address.

Fields:

- `Address`
- `Reference`
- `Value`, shown as `ON/OFF`
- `Note`

MVP does not provide a packed-byte or bit-order table view. Raw bit-packed response bytes are visible through the TX/RX log.

## 12. Notes

MVP supports a simple editable note/alias column.

Rules:

- Each row can have a `Note`.
- Notes are saved with the task.
- Notes are keyed by protocol address.
- Notes do not affect read/write behavior.
- MVP does not support unit, scale, offset, or per-row type metadata.

## 13. Read and Polling

Each task supports:

- `Read Once`
- `Start Poll`
- `Stop Poll`
- `Interval ms`

Polling rules:

- Default interval: `1000 ms`.
- Minimum interval: `100 ms`.
- Requests must not overlap. If a request is still running, the next poll cycle must not create a concurrent request for the same task.
- Timeout and Modbus exception do not disconnect the task.
- Continuous timeout does not stop polling.
- Connection-broken errors stop polling and move the task to an error/disconnected state.
- No automatic reconnect.
- No failure backoff.

## 14. Connection State

MVP only supports explicit connect/disconnect.

States:

- `Disconnected`
- `Connecting`
- `Connected`
- `Error`

Rules:

- `Connect` opens the TCP socket or serial port.
- `Disconnect` stops polling and releases the TCP socket or serial port.
- `Read Once`, `Start Poll`, and write operations are disabled while disconnected.
- `Stop Poll` stops polling but keeps the connection open.
- Switching tabs does not change connection or polling state.
- Closing a tab disconnects that task.

## 15. Write Behavior

### 15.1 Write Confirmation

MVP uses confirmation dialogs for all writes.

No direct in-table instant write is supported in MVP.

Write dialogs must show:

- `Unit ID`
- Function code
- Protocol address
- Reference address
- Current value when available
- New value

### 15.2 Single Writes

Coils:

- Single coil write uses `05 Write Single Coil`.
- Value input is `ON/OFF`.

Holding Registers:

- 16-bit single register write uses `06 Write Single Register`.
- Input accepts decimal and `0x` hexadecimal.

### 15.3 32-bit Typed Write

MVP supports single 32-bit typed writes for:

- `UInt32`
- `Int32`
- `Float32`

Rules:

- The user writes one combined 32-bit value from the 32-bit merged row.
- The application uses `16 Write Multiple Registers` to write two registers.
- The task-level byte order is used.
- The confirmation dialog must show the two underlying `UInt16` register values that will be written.
- Incomplete 32-bit rows cannot be written.

### 15.4 Multiple Writes

Multiple write behavior:

- The user selects continuous rows.
- `Write Multiple` opens a confirmation dialog.
- Coil tables write multiple values with `15 Write Multiple Coils`.
- Holding Register tables write multiple raw `UInt16` values with `16 Write Multiple Registers`.
- Batch `Float32`, `Int32`, or `UInt32` editing is not supported in MVP.

### 15.5 Readback After Write

After a successful write response, the application immediately reads back the current table.

Rules:

- If readback succeeds, the table updates with actual device values.
- If readback fails, the write success and readback failure are logged separately.
- If polling is active, write readback still occurs and the next poll should avoid sending an immediately overlapping request.

## 16. Stale Data

On read failure:

- Existing table values are preserved.
- The task displays a stale-data indicator.
- The UI should show when data became stale, for example `Data stale since HH:mm:ss`.
- A task that has never read successfully shows empty values.

## 17. Communication Log

Each task has a collapsible log panel.

Log entries include:

- Timestamp
- Direction: `TX`, `RX`, `INFO`, `ERROR`
- Raw hexadecimal frame when applicable
- Short operation summary
- Exception code and standard name when applicable

Frame visibility:

- TCP logs show MBAP + PDU bytes.
- RTU logs show complete ADU bytes: Unit ID + PDU + CRC.

MVP does not include:

- Full field-level frame decoder.
- Log export.

### 17.1 Log Limit

Each task keeps at most `1000` log entries.

When the limit is exceeded, the oldest entries are dropped.

### 17.2 Log Mode

Each task supports:

- `Requests + Errors`, default.
- `Errors Only`.

Rules:

- `Requests + Errors` logs normal read/write TX/RX entries and errors.
- `Errors Only` suppresses normal successful polling TX/RX entries.
- Errors are always logged.
- Writes are always logged because they are safety-critical.
- Log mode is saved with the task.

## 18. Exception Display

MVP displays exception code plus standard English name.

Examples:

- `Exception 01 Illegal Function`
- `Exception 02 Illegal Data Address`
- `Exception 03 Illegal Data Value`
- `Exception 04 Server Device Failure`
- `Exception 05 Acknowledge`
- `Exception 06 Server Device Busy`
- `Exception 08 Memory Parity Error`
- `Exception 0A Gateway Path Unavailable`
- `Exception 0B Gateway Target Device Failed to Respond`

Unknown exception format:

- `Exception 0xXX Unknown`

MVP does not show diagnostic suggestions.

## 19. Status and Statistics

Each task has a status area showing:

- Connection state.
- Polling state.
- Last request result.
- Last successful read time.
- Last round-trip time.
- Request count.
- Success count.
- Error count.
- Timeout count.

MVP supports `Reset Stats` for the current task.

## 20. Persistence

MVP automatically saves and restores recent tasks.

Saved data:

- Open task tabs.
- Task names.
- Connection configuration.
- Function code/table type.
- Start address.
- Quantity.
- Display mode.
- 32-bit byte order.
- Polling interval.
- Log mode.
- Row notes.

Not saved:

- Logs.
- Current register/coil values.
- Runtime connection state.
- Runtime polling state.
- Statistics.

On startup:

- Restore saved task tabs.
- Do not auto-connect.
- Do not auto-start polling.

## 21. Clipboard

MVP supports copying selected table content as TSV.

Fields:

- `Address`
- `Reference`
- `Raw Value`
- `Display Value`
- `Note`

Rules:

- `Cmd/Ctrl + C` copies selected rows or cells.
- CSV file export is not supported in MVP.

## 22. UI Layout

MVP uses a top task-tab layout.

Main structure:

- Top application bar.
- Task tabs.
- Current task workspace.
- Connection configuration area.
- Operation toolbar.
- Data table.
- Collapsible communication log.
- Status/statistics area.

Core actions:

- `New Task`
- `Duplicate Task`
- `Rename`
- `Close`
- `Connect`
- `Disconnect`
- `Read Once`
- `Start Poll`
- `Stop Poll`
- `Write`
- `Write Multiple`
- `Reset Stats`
- `Toggle Log`
- `About`

Empty state:

- Show a clear `New Task` action.
- Do not include sample tasks.
- Do not include first-run tutorial flow.

## 23. Theme and Language

Theme:

- MVP follows system light/dark appearance.
- No manual theme switcher.

Language:

- MVP UI uses English.
- No i18n framework in MVP.

## 24. Shortcuts

MVP defines a small fixed shortcut set.

Suggested shortcuts:

- `Cmd/Ctrl + N`: New Task
- `Cmd/Ctrl + W`: Close Task
- `Cmd/Ctrl + R`: Read Once
- `Cmd/Ctrl + Enter`: Connect / Disconnect
- `Space`: Start / Stop Poll, only when focus is not inside an input or editing control
- `Esc`: Close dialog

Shortcut customization is not supported.

If shortcut implementation conflicts with Wails menus or input focus handling, shortcuts may be deferred behind core debugging behavior.

## 25. Menu Bar

MVP should include a basic native menu if Wails integration cost is low.

Menu target:

- `File`
  - `New Task`
  - `Duplicate Task`
  - `Close Task`
  - `Quit`
- `Connection`
  - `Connect`
  - `Disconnect`
  - `Read Once`
  - `Start Poll`
  - `Stop Poll`
- `View`
  - `Toggle Log`
- `Help`
  - `About`

Menu bar priority is lower than core debugging functionality.

## 26. Release Targets

MVP release targets:

- macOS
- Windows

Linux is not a first-class MVP release target.

Linux direction:

- Avoid architecture choices that block Linux later.
- Source-level support may exist.
- No Linux installer/package commitment for MVP.

## 27. Technical Strategy

Technology stack:

- Go
- Wails
- Svelte frontend

Modbus implementation:

- Use a mature serial-port library for cross-platform serial access.
- Implement a minimal in-house Modbus protocol layer for supported MVP function codes.

Reasoning:

- MVP only supports a small function-code set.
- Raw TX/RX logging is a core product need.
- In-house protocol framing gives direct control over TCP MBAP, RTU CRC, exception mapping, timeout behavior, and logging.
- Serial port platform details should not be self-implemented.

## 28. Development Test Harness

Engineering plan includes Modbus mock/test harnesses, but they are not user-facing features.

Targets:

- TCP mock server for integration tests.
- RTU transport abstraction with memory/mock implementation.

Test coverage should include:

- `01/02/03/04` reads.
- `05/06/15/16` writes.
- Timeout.
- Exception responses.
- CRC mismatch for RTU.
- Connection-broken behavior.
- Log entry generation.
- Statistics updates.

## 29. Open Items for Later Definition

The following details are intentionally not finalized in this document:

- Exact frontend component hierarchy.
- Exact Go package structure.
- Persistence file path and JSON schema.
- Full connection/task state machine diagram.
- Validation message wording.
- Windows installer/signing flow.
- macOS signing/notarization flow.
- Detailed test matrix.
