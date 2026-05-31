<script>
  import { onDestroy, onMount } from "svelte";
  import PlugIcon from "@lucide/svelte/icons/plug";
  import UnplugIcon from "@lucide/svelte/icons/unplug";
  import RefreshCwIcon from "@lucide/svelte/icons/refresh-cw";
  import RotateCcwIcon from "@lucide/svelte/icons/rotate-ccw";
  import TerminalIcon from "@lucide/svelte/icons/terminal";
  import PlusIcon from "@lucide/svelte/icons/plus";
  import PlayIcon from "@lucide/svelte/icons/play";
  import SquareIcon from "@lucide/svelte/icons/square";
  import PencilIcon from "@lucide/svelte/icons/pencil";
  import PencilRulerIcon from "@lucide/svelte/icons/pencil-ruler";
  import CopyIcon from "@lucide/svelte/icons/copy";
  import XIcon from "@lucide/svelte/icons/x";
  import InfoIcon from "@lucide/svelte/icons/info";
  import SettingsIcon from "@lucide/svelte/icons/settings";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Input } from "$lib/components/ui/input/index.js";
  import { Label } from "$lib/components/ui/label/index.js";
  import * as Table from "$lib/components/ui/table/index.js";
  import * as Dialog from "$lib/components/ui/dialog/index.js";

  // --- Storage ---
  const STORAGE_KEY_V3 = "modbus-desktop.tasks.v3";
  const STORAGE_KEY_V2 = "modbus-desktop.tasks.v2";

  // --- Format options ---
  const FORMAT_OPTIONS = [
    { value: "raw", label: "UInt16" },
    { value: "int16", label: "Int16" },
    { value: "hex", label: "Hex" },
    { value: "binary", label: "Binary" },
    { value: "uint32-be", label: "UInt32 BE" },
    { value: "uint32-le", label: "UInt32 LE" },
    { value: "int32-be", label: "Int32 BE" },
    { value: "int32-le", label: "Int32 LE" },
    { value: "float32-be", label: "Float32 BE" },
    { value: "float32-le", label: "Float32 LE" },
  ];

  // --- Task factory ---
  function defaultRuntimeState() {
    return {
      connectionState: "Disconnected",
      lastResult: "Idle",
      lastSuccessTime: "",
      lastRttMs: 0,
      requestCount: 0,
      successCount: 0,
      errorCount: 0,
      timeoutCount: 0,
    };
  }

  function createTask(overrides = {}) {
    const base = {
      id: crypto.randomUUID(),
      name: "",
      manualName: false,
      connectionType: "TCP",
      host: "127.0.0.1",
      port: 502,
      unitId: 1,
      timeoutMs: 1000,
      serialPort: "",
      baudRate: 9600,
      dataBits: 8,
      parity: "N",
      stopBits: 1,
      tableType: "holding",
      startAddress: 0,
      quantity: 10,
      pollIntervalMs: 1000,
      logMode: "Requests + Errors",
      rowFormats: {},
      notes: {},
      ...defaultRuntimeState(),
      values: [],
      logs: [],
      logOpen: true,
      staleSince: "",
      polling: false,
      busy: false,
      readInFlight: false,
      selectedAddresses: [],
      writeDialogOpen: false,
      writeBusy: false,
      pendingWrite: null,
      writeValue: "",
      writeValues: [],
    };
    const t = { ...base, ...overrides };
    if (!t.manualName) t.name = generatedName(t);
    return t;
  }

  // --- App state ---
  let tasks = $state([]);
  let activeTaskId = $state("");
  let storageReady = $state(false);
  let aboutOpen = $state(false);
  let serialPorts = $state([]);
  let appVersion = $state("");

  // New/Edit task dialog
  let taskDialogOpen = $state(false);
  let taskDialogMode = $state("new"); // "new" | "edit"
  let taskDialogDraft = $state(null);

  const pollTimers = new Map();

  let task = $derived(tasks.find((t) => t.id === activeTaskId) ?? null);

  // --- Lifecycle ---
  onMount(() => {
    loadSavedTasks();
    storageReady = true;
    window.addEventListener("keydown", handleGlobalKey);
    refreshSerialPorts();
    const app = backend();
    if (app) app.GetVersion().then((v) => (appVersion = v)).catch(() => {});
    return () => window.removeEventListener("keydown", handleGlobalKey);
  });

  $effect(() => {
    if (storageReady && typeof localStorage !== "undefined") {
      localStorage.setItem(STORAGE_KEY_V3, JSON.stringify(persistedSnapshot()));
    }
  });

  onDestroy(() => {
    for (const [id] of pollTimers) {
      const t = tasks.find((t) => t.id === id);
      if (t) stopPoll(t, false);
    }
  });

  // --- Persistence ---
  function persistedSnapshot() {
    return {
      activeTaskId,
      tasks: tasks.map((t) => ({
        id: t.id,
        name: t.name,
        manualName: t.manualName,
        connectionType: t.connectionType,
        host: t.host,
        port: t.port,
        unitId: t.unitId,
        timeoutMs: t.timeoutMs,
        serialPort: t.serialPort,
        baudRate: t.baudRate,
        dataBits: t.dataBits,
        parity: t.parity,
        stopBits: t.stopBits,
        tableType: t.tableType,
        startAddress: t.startAddress,
        quantity: t.quantity,
        pollIntervalMs: t.pollIntervalMs,
        logMode: t.logMode,
        rowFormats: t.rowFormats,
        notes: t.notes,
      })),
    };
  }

  function loadSavedTasks() {
    if (typeof localStorage === "undefined") return;
    let saved = null;
    try {
      saved = JSON.parse(localStorage.getItem(STORAGE_KEY_V3) || "null");
    } catch (_) {}

    // Migrate from v2 if v3 not found
    if (!saved?.tasks?.length) {
      try {
        const v2 = JSON.parse(localStorage.getItem(STORAGE_KEY_V2) || "null");
        if (v2?.tasks?.length) {
          saved = {
            activeTaskId: v2.activeTaskId,
            tasks: v2.tasks.map((t) => ({ ...t, rowFormats: {} })),
          };
        }
      } catch (_) {}
    }

    if (saved?.tasks?.length) {
      tasks = saved.tasks.map((s) =>
        createTask({
          ...s,
          rowFormats: s.rowFormats || {},
          notes: s.notes || {},
          ...defaultRuntimeState(),
          values: [],
          logs: [],
          logOpen: true,
          staleSince: "",
          polling: false,
          busy: false,
          readInFlight: false,
          selectedAddresses: [],
          writeDialogOpen: false,
          writeBusy: false,
          pendingWrite: null,
          writeValue: "",
          writeValues: [],
        })
      );
      activeTaskId = saved.activeTaskId && tasks.find((t) => t.id === saved.activeTaskId) ? saved.activeTaskId : tasks[0]?.id ?? "";
      return;
    }

    const first = createTask();
    tasks = [first];
    activeTaskId = first.id;
  }

  // --- Task dialog ---
  function openNewTaskDialog() {
    taskDialogDraft = createTask();
    taskDialogMode = "new";
    taskDialogOpen = true;
    if (taskDialogDraft.connectionType === "RTU") refreshSerialPorts();
  }

  function openEditTaskDialog() {
    if (!task) return;
    taskDialogDraft = { ...task };
    taskDialogMode = "edit";
    taskDialogOpen = true;
    if (taskDialogDraft.connectionType === "RTU") refreshSerialPorts();
  }

  function confirmTaskDialog() {
    if (!taskDialogDraft) return;
    if (!taskDialogDraft.manualName) taskDialogDraft.name = generatedName(taskDialogDraft);

    if (taskDialogMode === "new") {
      const t = createTask({
        ...taskDialogDraft,
        id: taskDialogDraft.id || crypto.randomUUID(),
        ...defaultRuntimeState(),
        values: [],
        logs: [],
        logOpen: true,
        staleSince: "",
        polling: false,
        busy: false,
        readInFlight: false,
        selectedAddresses: [],
        writeDialogOpen: false,
        writeBusy: false,
        pendingWrite: null,
        writeValue: "",
        writeValues: [],
      });
      tasks = [...tasks, t];
      activeTaskId = t.id;
    } else {
      const existing = tasks.find((t) => t.id === taskDialogDraft.id);
      if (existing) {
        const configChanged =
          existing.tableType !== taskDialogDraft.tableType ||
          existing.startAddress !== taskDialogDraft.startAddress ||
          existing.quantity !== taskDialogDraft.quantity;
        Object.assign(existing, {
          name: taskDialogDraft.name,
          manualName: taskDialogDraft.manualName,
          connectionType: taskDialogDraft.connectionType,
          host: taskDialogDraft.host,
          port: taskDialogDraft.port,
          unitId: taskDialogDraft.unitId,
          timeoutMs: taskDialogDraft.timeoutMs,
          serialPort: taskDialogDraft.serialPort,
          baudRate: taskDialogDraft.baudRate,
          dataBits: taskDialogDraft.dataBits,
          parity: taskDialogDraft.parity,
          stopBits: taskDialogDraft.stopBits,
          tableType: taskDialogDraft.tableType,
          startAddress: taskDialogDraft.startAddress,
          quantity: taskDialogDraft.quantity,
          pollIntervalMs: taskDialogDraft.pollIntervalMs,
          logMode: taskDialogDraft.logMode,
        });
        if (configChanged) {
          existing.values = [];
          existing.selectedAddresses = [];
          existing.staleSince = "";
        }
      }
    }
    taskDialogOpen = false;
  }

  // --- Task management ---
  function duplicateTask() {
    if (!task) return;
    const copy = createTask({
      connectionType: task.connectionType,
      host: task.host,
      port: task.port,
      unitId: task.unitId,
      timeoutMs: task.timeoutMs,
      serialPort: task.serialPort,
      baudRate: task.baudRate,
      dataBits: task.dataBits,
      parity: task.parity,
      stopBits: task.stopBits,
      tableType: task.tableType,
      startAddress: task.startAddress,
      quantity: task.quantity,
      pollIntervalMs: task.pollIntervalMs,
      logMode: task.logMode,
      rowFormats: { ...task.rowFormats },
      notes: { ...task.notes },
      name: task.name + " (copy)",
      manualName: true,
    });
    const idx = tasks.findIndex((t) => t.id === activeTaskId);
    tasks = [...tasks.slice(0, idx + 1), copy, ...tasks.slice(idx + 1)];
    activeTaskId = copy.id;
  }

  async function closeTask(t) {
    stopPoll(t, false);
    const app = backend();
    if (app) {
      try {
        await app.CloseTask(t.id);
      } catch (_) {}
    }
    const idx = tasks.findIndex((x) => x.id === t.id);
    tasks = tasks.filter((x) => x.id !== t.id);
    if (activeTaskId === t.id) {
      activeTaskId = tasks[Math.min(idx, tasks.length - 1)]?.id ?? "";
    }
  }

  // --- Backend ---
  function backend() {
    if (typeof window === "undefined") return null;
    return window.go?.main?.App ?? null;
  }

  async function refreshSerialPorts() {
    const app = backend();
    if (!app) return;
    try {
      serialPorts = (await app.GetSerialPorts()) ?? [];
    } catch (_) {
      serialPorts = [];
    }
  }

  // --- Names ---
  function generatedName(t) {
    const end = Number(t.startAddress) + Number(t.quantity) - 1;
    const conn = t.connectionType === "RTU" ? (t.serialPort || "RTU") : (t.host || "TCP");
    return `${conn} ${tableShortName(t)} ${t.startAddress}-${end}`;
  }

  // --- Connection ---
  async function connect(t) {
    const app = backend();
    if (!app) {
      addLog(t, "ERROR", "Wails backend is unavailable");
      return;
    }
    t.busy = true;
    try {
      let response;
      if (t.connectionType === "RTU") {
        response = await app.ConnectRTU(t.id, {
          port: t.serialPort,
          baudRate: Number(t.baudRate),
          dataBits: Number(t.dataBits),
          parity: t.parity,
          stopBits: Number(t.stopBits),
          unitId: Number(t.unitId),
          timeoutMs: Number(t.timeoutMs),
        });
      } else {
        response = await app.ConnectTCP(t.id, {
          host: t.host,
          port: Number(t.port),
          unitId: Number(t.unitId),
          timeoutMs: Number(t.timeoutMs),
        });
      }
      mergeState(t, response.state);
      addLog(t, response.ok ? "INFO" : "ERROR", response.message);
    } catch (error) {
      addLog(t, "ERROR", errorMessage(error));
    } finally {
      t.busy = false;
    }
  }

  async function disconnect(t) {
    const app = backend();
    if (!app) return;
    stopPoll(t, false);
    t.busy = true;
    try {
      const response = await app.DisconnectTask(t.id);
      mergeState(t, response.state);
      addLog(t, "INFO", response.message);
    } catch (error) {
      addLog(t, "ERROR", errorMessage(error));
    } finally {
      t.busy = false;
    }
  }

  // --- Read / Poll ---
  async function readOnce(t) {
    await runRead(t, false);
  }

  async function runRead(t, fromPoll, force = false) {
    const app = backend();
    if (!app) {
      addLog(t, "ERROR", "Wails backend is unavailable");
      return;
    }
    if (t.readInFlight && !force) return;

    t.readInFlight = true;
    t.busy = true;
    try {
      const method = readMethod(t);
      const response = await app[method](t.id, {
        startAddress: Number(t.startAddress),
        quantity: Number(t.quantity),
      });
      mergeState(t, response.state);
      const logNormal = !fromPoll || t.logMode !== "Errors Only";
      if (response.txHex && logNormal) addLog(t, "TX", readSummary(t), response.txHex);
      if (response.rxHex && (logNormal || !response.ok))
        addLog(t, response.ok ? "RX" : "ERROR", response.ok ? "Read response" : response.error, response.rxHex);
      if (response.ok) {
        t.values = response.values ?? [];
        t.staleSince = "";
      } else {
        if (!response.rxHex) addLog(t, "ERROR", response.error || "Read failed");
        if (t.values.length > 0 && !t.staleSince) t.staleSince = new Date().toLocaleTimeString();
      }
      if (fromPoll && response.state?.connectionState === "Error") {
        stopPoll(t, false);
        addLog(t, "INFO", "Polling stopped after connection error");
      }
    } catch (error) {
      addLog(t, "ERROR", errorMessage(error));
      if (fromPoll) stopPoll(t, false);
    } finally {
      t.readInFlight = false;
      t.busy = false;
    }
  }

  function startPoll(t) {
    if (t.connectionState !== "Connected" || t.polling) return;
    const interval = Math.max(100, Number(t.pollIntervalMs) || 1000);
    t.pollIntervalMs = interval;
    t.polling = true;
    addLog(t, "INFO", `Polling started (${interval} ms)`);
    void runRead(t, true);
    pollTimers.set(
      t.id,
      setInterval(() => {
        if (!t.readInFlight) void runRead(t, true);
      }, interval)
    );
  }

  function stopPoll(t, log = true) {
    const timer = pollTimers.get(t.id);
    if (timer) {
      clearInterval(timer);
      pollTimers.delete(t.id);
    }
    if (t.polling && log) addLog(t, "INFO", "Polling stopped");
    t.polling = false;
  }

  // --- Write ---
  function openWriteDialog(t, row) {
    if (row.consumed || row.writable === false) return;
    const current = cellText(row.display !== "" && row.display !== undefined && row.display !== null ? row.display : row.rawValue);
    t.pendingWrite = { address: row.noteAddress, reference: row.reference, current, fmt: row.fmt };
    if (t.tableType === "coils") {
      t.writeValue = row.display === "ON" ? "OFF" : "ON";
    } else if (is32Fmt(row.fmt)) {
      t.writeValue = current;
    } else {
      t.writeValue = cellText(row.rawValue);
    }
    t.writeDialogOpen = true;
  }

  function openMultipleWriteDialog(t) {
    const chosen = selectedWriteRows(t);
    if (chosen.length === 0) return;
    if (!isContinuousSelection(t)) {
      addLog(t, "ERROR", "Select continuous rows before Write Multiple");
      return;
    }
    const first = chosen[0];
    const last = chosen[chosen.length - 1];
    t.pendingWrite = {
      multiple: true,
      address: first.noteAddress,
      reference: chosen.length === 1 ? first.reference : `${first.reference}-${last.reference}`,
      current: `${chosen.length} rows`,
      rows: chosen,
      fmt: "raw",
    };
    t.writeValues = chosen.map((row) => {
      if (t.tableType === "coils") return row.display === "ON" ? "ON" : "OFF";
      return cellText(row.rawValue);
    });
    t.writeDialogOpen = true;
  }

  async function confirmWrite(t) {
    const app = backend();
    if (!app || !t.pendingWrite) return;
    if (t.readInFlight) {
      addLog(t, "INFO", "Write waits for the current request to finish");
      return;
    }
    const request = writeRequest(t);
    if (!request.ok) {
      addLog(t, "ERROR", request.error);
      return;
    }

    t.readInFlight = true;
    t.writeBusy = true;
    t.busy = true;
    let shouldReadBack = false;
    try {
      const method = writeMethod(t);
      const response = await app[method](t.id, request.payload);
      mergeState(t, response.state);
      if (response.txHex) addLog(t, "TX", writeSummary(t), response.txHex);
      if (response.rxHex) addLog(t, response.ok ? "RX" : "ERROR", response.ok ? "Write response" : response.error, response.rxHex);
      if (!response.ok && !response.rxHex) addLog(t, "ERROR", response.error || "Write failed");
      if (response.state?.connectionState === "Error") {
        stopPoll(t, false);
        addLog(t, "INFO", "Polling stopped after connection error");
      }
      if (response.ok) {
        t.writeDialogOpen = false;
        shouldReadBack = true;
      }
    } catch (error) {
      addLog(t, "ERROR", errorMessage(error));
    } finally {
      t.writeBusy = false;
      t.busy = false;
      if (!shouldReadBack) t.readInFlight = false;
    }
    if (shouldReadBack) await runRead(t, false, true);
  }

  // --- Stats ---
  async function resetStats(t) {
    const app = backend();
    if (!app) return;
    const state = await app.ResetStats(t.id);
    mergeState(t, state);
    addLog(t, "INFO", "Stats reset");
  }

  // --- Log ---
  function addLog(t, direction, summary, hex = "") {
    t.logs = [
      { time: new Date().toLocaleTimeString(), direction, summary, hex: formatHex(hex) },
      ...t.logs,
    ].slice(0, 1000);
  }

  // --- Helpers ---
  function mergeState(t, s) {
    if (!s) return;
    t.connectionState = s.connectionState;
    t.lastResult = s.lastResult;
    t.lastSuccessTime = s.lastSuccessTime;
    t.lastRttMs = s.lastRttMs;
    t.requestCount = s.requestCount;
    t.successCount = s.successCount;
    t.errorCount = s.errorCount;
    t.timeoutCount = s.timeoutCount;
  }

  function formatHex(hex) {
    return (hex || "").replace(/(..)/g, "$1 ").trim();
  }

  function errorMessage(error) {
    return error?.message || String(error || "Unexpected backend error");
  }

  function cellText(value) {
    return value === undefined || value === null ? "" : String(value);
  }

  function isEditingTarget(target) {
    return ["INPUT", "TEXTAREA", "SELECT"].includes(target?.tagName);
  }

  // --- Table helpers ---
  function isBitTable(t) {
    return t.tableType === "coils" || t.tableType === "discrete";
  }

  function isWritableTable(t) {
    return t.tableType === "coils" || t.tableType === "holding";
  }

  function is32Fmt(fmt) {
    return typeof fmt === "string" && fmt.includes("32");
  }

  function isMultipleWriteMode(t) {
    return t.tableType === "coils" || t.tableType === "holding";
  }

  function rangeLimit(t) {
    return isBitTable(t) ? 2000 : 125;
  }

  function tableShortName(t) {
    switch (t.tableType) {
      case "coils": return "Coil";
      case "discrete": return "DI";
      case "input": return "IR";
      default: return "HR";
    }
  }

  function referenceBase(t) {
    switch (t.tableType) {
      case "coils": return 1;
      case "discrete": return 10001;
      case "input": return 30001;
      default: return 40001;
    }
  }

  function reference(t, address) {
    return String(referenceBase(t) + address);
  }

  function readMethod(t) {
    switch (t.tableType) {
      case "coils": return "ReadCoils";
      case "discrete": return "ReadDiscreteInputs";
      case "input": return "ReadInputRegisters";
      default: return "ReadHoldingRegisters";
    }
  }

  function readSummary(t) {
    switch (t.tableType) {
      case "coils": return "01 Read Coils";
      case "discrete": return "02 Read Discrete Inputs";
      case "input": return "04 Read Input Registers";
      default: return "03 Read Holding Registers";
    }
  }

  function writeMethod(t) {
    const pw = t.pendingWrite;
    if (pw?.multiple && t.tableType === "coils") return "WriteMultipleCoils";
    if (pw?.multiple) return "WriteMultipleRegisters";
    if (t.tableType === "coils") return "WriteSingleCoil";
    return is32Fmt(pw?.fmt) ? "WriteMultipleRegisters" : "WriteSingleRegister";
  }

  function writeSummary(t) {
    const pw = t.pendingWrite;
    if (pw?.multiple && t.tableType === "coils") return "15 Write Multiple Coils";
    if (pw?.multiple) return "16 Write Multiple Registers";
    if (t.tableType === "coils") return "05 Write Single Coil";
    return is32Fmt(pw?.fmt) ? "16 Write Multiple Registers" : "06 Write Single Register";
  }

  // --- Display computation ---
  function computeDisplay(fmt, v1, v2) {
    if (v1 === undefined || v1 === null) return "";
    const n1 = Number(v1);
    switch (fmt) {
      case "int16":
        return n1 > 32767 ? n1 - 65536 : n1;
      case "hex":
        return `0x${n1.toString(16).toUpperCase().padStart(4, "0")}`;
      case "binary":
        return `0b${n1.toString(2).padStart(16, "0")}`;
      case "uint32-be":
      case "uint32-le":
      case "int32-be":
      case "int32-le":
      case "float32-be":
      case "float32-le": {
        if (v2 === undefined || v2 === null) return "?";
        const n2 = Number(v2);
        const bytes = fmt.endsWith("-be")
          ? [(n1 >> 8) & 0xff, n1 & 0xff, (n2 >> 8) & 0xff, n2 & 0xff]
          : [(n2 >> 8) & 0xff, n2 & 0xff, (n1 >> 8) & 0xff, n1 & 0xff];
        const view = new DataView(Uint8Array.from(bytes).buffer);
        if (fmt.startsWith("float32")) return Number(view.getFloat32(0, false).toPrecision(7));
        if (fmt.startsWith("int32")) return view.getInt32(0, false);
        return view.getUint32(0, false);
      }
      default:
        return n1;
    }
  }

  function registersFrom32Input(fmt, inputStr) {
    const raw = String(inputStr).trim();
    if (!raw) return null;
    const bytes = new Uint8Array(4);
    const view = new DataView(bytes.buffer);
    if (fmt.startsWith("float32")) {
      const v = Number(raw);
      if (!Number.isFinite(v)) return null;
      view.setFloat32(0, v, false);
    } else if (fmt.startsWith("int32")) {
      const v = Number(raw);
      if (!Number.isInteger(v) || v < -2147483648 || v > 2147483647) return null;
      view.setInt32(0, v, false);
    } else {
      const v = Number(raw);
      if (!Number.isInteger(v) || v < 0 || v > 4294967295) return null;
      view.setUint32(0, v, false);
    }
    const b = Array.from(bytes);
    const [b0, b1, b2, b3] = fmt.endsWith("-be") ? b : [b[2], b[3], b[0], b[1]];
    return [(b0 << 8) | b1, (b2 << 8) | b3];
  }

  // --- Row building ---
  function rows(t) {
    const quantity = Math.max(0, Math.min(rangeLimit(t), Number(t.quantity) || 0));
    if (isBitTable(t)) {
      return Array.from({ length: quantity }, (_, i) => {
        const address = Number(t.startAddress) + i;
        const value = t.values[i];
        return {
          address,
          reference: reference(t, address),
          rawValue: value === undefined ? "" : value,
          display: value === undefined ? "" : value ? "ON" : "OFF",
          note: t.notes[address] ?? "",
          noteAddress: address,
          consumed: false,
          fmt: "raw",
        };
      });
    }

    const result = [];
    let skip = false;
    for (let i = 0; i < quantity; i++) {
      const address = Number(t.startAddress) + i;
      const v1 = t.values[i];
      const v2 = t.values[i + 1];
      const fmt = t.rowFormats[address] || "raw";
      const consumed = skip;
      skip = false;

      if (consumed) {
        result.push({
          address,
          reference: reference(t, address),
          rawValue: v1 === undefined ? "" : v1,
          display: "-",
          fmt: "",
          note: t.notes[address] ?? "",
          noteAddress: address,
          consumed: true,
        });
      } else {
        const is32 = is32Fmt(fmt);
        result.push({
          address,
          reference: reference(t, address),
          rawValue: v1 === undefined ? "" : v1,
          display: v1 === undefined ? "" : computeDisplay(fmt, v1, v2),
          fmt,
          note: t.notes[address] ?? "",
          noteAddress: address,
          consumed: false,
          is32,
        });
        if (is32 && i + 1 < quantity) skip = true;
      }
    }
    return result;
  }

  // --- Selection ---
  function isRowSelectable(t, row) {
    return !row.consumed && !row.is32 && Number.isInteger(row.noteAddress);
  }

  function isSelected(t, row) {
    return t.selectedAddresses.includes(row.noteAddress);
  }

  function toggleSelected(t, row, checked) {
    if (!isRowSelectable(t, row)) return;
    if (checked) {
      t.selectedAddresses = [...new Set([...t.selectedAddresses, row.noteAddress])].sort((a, b) => a - b);
    } else {
      t.selectedAddresses = t.selectedAddresses.filter((a) => a !== row.noteAddress);
    }
  }

  function selectedRows(t) {
    const rowMap = new Map(rows(t).filter((r) => isRowSelectable(t, r)).map((r) => [r.noteAddress, r]));
    return t.selectedAddresses.map((a) => rowMap.get(a)).filter(Boolean);
  }

  function selectedWriteRows(t) {
    if (!isMultipleWriteMode(t)) return [];
    return selectedRows(t).filter((r) => !r.consumed && r.writable !== false);
  }

  function isContinuousSelection(t) {
    const chosen = selectedWriteRows(t);
    if (chosen.length === 0) return false;
    const addrs = chosen.map((r) => r.noteAddress).sort((a, b) => a - b);
    return addrs.every((a, i) => i === 0 || a === addrs[i - 1] + 1);
  }

  // --- Write request building ---
  function writeRequest(t) {
    const pw = t.pendingWrite;
    if (pw?.multiple) {
      if (t.tableType === "coils") {
        return { ok: true, payload: { startAddress: pw.address, values: t.writeValues.map((v) => v === "ON") } };
      }
      const regs = t.writeValues.map((v) => Number(String(v).trim()));
      if (regs.some((v) => !Number.isInteger(v) || v < 0 || v > 65535))
        return { ok: false, error: "Each value must be 0-65535" };
      return { ok: true, payload: { startAddress: pw.address, values: regs } };
    }
    if (t.tableType === "coils") {
      return { ok: true, payload: { address: pw.address, value: t.writeValue === "ON" } };
    }
    if (!is32Fmt(pw?.fmt)) {
      return { ok: true, payload: { address: pw.address, value: t.writeValue } };
    }
    const regs = registersFrom32Input(pw.fmt, t.writeValue);
    if (!regs) return { ok: false, error: `New value is not a valid ${pw.fmt}` };
    return { ok: true, payload: { startAddress: pw.address, values: regs } };
  }

  // --- Clipboard ---
  function handleCopyShortcut(t, event) {
    const chosen = selectedRows(t);
    if (chosen.length === 0) return;
    event.preventDefault();
    void copyTSV(t, chosen);
  }

  async function copyTSV(t, chosen) {
    const tsv = [
      ["Address", "Reference", "Raw Value", "Display Value", "Note"],
      ...chosen.map((r) => [r.address, r.reference, r.rawValue, r.display, r.note]),
    ]
      .map((cols) => cols.map((v) => cellText(v).replaceAll("\t", " ").replaceAll("\n", " ")).join("\t"))
      .join("\n");
    try {
      if (navigator.clipboard?.writeText) {
        await navigator.clipboard.writeText(tsv);
      } else {
        const ta = document.createElement("textarea");
        ta.value = tsv;
        ta.style.position = "fixed";
        ta.style.left = "-9999px";
        document.body.appendChild(ta);
        ta.select();
        document.execCommand("copy");
        ta.remove();
      }
      addLog(t, "INFO", `Copied ${chosen.length} row${chosen.length === 1 ? "" : "s"} as TSV`);
    } catch (error) {
      addLog(t, "ERROR", `Copy failed: ${errorMessage(error)}`);
    }
  }

  // --- Keyboard shortcuts ---
  function handleGlobalKey(event) {
    const key = event.key?.toLowerCase();
    const mod = event.metaKey || event.ctrlKey;
    const inInput = isEditingTarget(event.target);

    if (mod && !event.shiftKey && !event.altKey) {
      if (key === "n") { event.preventDefault(); openNewTaskDialog(); return; }
      if (key === "w" && task) { event.preventDefault(); void closeTask(task); return; }
      if (key === "r" && task) {
        event.preventDefault();
        if (!task.busy && task.connectionState === "Connected") void readOnce(task);
        return;
      }
      if (key === "enter" && task) {
        event.preventDefault();
        if (task.connectionState === "Connected") void disconnect(task);
        else if (!task.busy) void connect(task);
        return;
      }
      if (key === "c" && task) { handleCopyShortcut(task, event); return; }
    }

    if (key === " " && !inInput && task) {
      event.preventDefault();
      if (task.polling) stopPoll(task, true);
      else if (!task.busy && task.connectionState === "Connected") startPoll(task);
    }
  }

  // --- Summary bar helpers ---
  function summaryConnection(t) {
    if (t.connectionType === "RTU") {
      return `${t.serialPort || "—"} · ${t.baudRate} ${t.parity === "N" ? "N" : t.parity} ${t.dataBits} ${t.stopBits}`;
    }
    return `${t.host || "—"}:${t.port}`;
  }

  function summaryTableType(t) {
    switch (t.tableType) {
      case "coils": return "Coils";
      case "discrete": return "Discrete Inputs";
      case "input": return "Input Registers";
      default: return "Holding Registers";
    }
  }

  function stateColor(t) {
    if (t.polling) return "bg-green-500";
    if (t.connectionState === "Connected") return "bg-blue-500";
    if (t.connectionState === "Error") return "bg-red-500";
    return "bg-muted-foreground/40";
  }
</script>

<svelte:head>
  <title>ModbusDesktop</title>
</svelte:head>

<main class="flex min-h-screen flex-col bg-background text-foreground">
  <!-- ── App bar ── -->
  <header class="flex h-12 shrink-0 items-center justify-between border-b bg-muted px-4 shadow-sm">
    <img src="/modbus.svg" alt="ModbusDesktop" class="h-7 object-contain" />

    {#if task}
      <div class="flex items-center gap-1">
        {#if task.connectionState === "Connected"}
          <Button variant="outline" size="sm" onclick={() => void disconnect(task)} disabled={task.busy}>
            <UnplugIcon class="size-4" />
            Disconnect
          </Button>
        {:else}
          <Button size="sm" onclick={() => void connect(task)} disabled={task.busy}>
            <PlugIcon class="size-4" />
            Connect
          </Button>
        {/if}

        <Button variant="secondary" size="sm" onclick={() => void readOnce(task)} disabled={task.writeBusy || task.connectionState !== "Connected"}>
          <RefreshCwIcon class={task.busy && !task.polling && !task.writeBusy ? "animate-spin" : ""} />
          Read Once
        </Button>

        {#if task.polling}
          <Button variant="outline" size="sm" onclick={() => stopPoll(task, true)}>
            <SquareIcon class="size-4" />
            Stop Poll
          </Button>
        {:else}
          <Button variant="secondary" size="sm" onclick={() => startPoll(task)} disabled={task.connectionState !== "Connected"}>
            <PlayIcon class="size-4" />
            Start Poll
          </Button>
        {/if}

        {#if isMultipleWriteMode(task)}
          <Button
            variant="secondary"
            size="icon"
            class="size-8"
            title="Write Multiple{selectedWriteRows(task).length ? ` (${selectedWriteRows(task).length} rows selected)` : ''}"
            onclick={() => openMultipleWriteDialog(task)}
            disabled={task.busy || task.connectionState !== "Connected" || selectedWriteRows(task).length === 0 || !isContinuousSelection(task)}
          >
            <PencilIcon class="size-4" />
          </Button>
        {/if}

        <div class="mx-1 h-5 w-px bg-border"></div>

        <Button variant="ghost" size="sm" onclick={duplicateTask} title="Duplicate task">
          <CopyIcon class="size-4" />
        </Button>

        <Button variant="ghost" size="sm" onclick={openEditTaskDialog} title="Task settings">
          <SettingsIcon class="size-4" />
        </Button>
      </div>
    {/if}

    <Button variant="ghost" size="sm" onclick={() => (aboutOpen = true)} title="About">
      <InfoIcon class="size-4" />
    </Button>
  </header>

  <!-- ── Tab bar ── -->
  <div class="flex shrink-0 items-center gap-0 overflow-x-auto border-b px-2">
    {#each tasks as t (t.id)}
      <div
        role="tab"
        tabindex="0"
        aria-selected={t.id === activeTaskId}
        class="group flex min-w-0 max-w-[200px] cursor-pointer items-center gap-1.5 border-b-2 px-3 py-1.5 text-sm transition-colors {t.id === activeTaskId
          ? 'border-primary text-foreground'
          : 'border-transparent text-muted-foreground hover:text-foreground'}"
        onclick={() => (activeTaskId = t.id)}
        onkeydown={(e) => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); activeTaskId = t.id; } }}
        title={t.name}
      >
        <span class="size-1.5 shrink-0 rounded-full {stateColor(t)}"></span>
        <span class="min-w-0 truncate">{t.name}</span>
        <button
          class="ml-0.5 shrink-0 rounded p-0.5 opacity-0 transition-opacity hover:bg-muted group-hover:opacity-100 {t.id === activeTaskId ? 'opacity-60' : ''}"
          onclick={(e) => { e.stopPropagation(); void closeTask(t); }}
          title="Close task"
          aria-label="Close task"
        >
          <XIcon class="size-3" />
        </button>
      </div>
    {/each}
    <button
      class="flex shrink-0 items-center gap-1 rounded px-2 py-1.5 text-sm text-muted-foreground hover:bg-muted hover:text-foreground"
      onclick={openNewTaskDialog}
      title="New Task (⌘N)"
      aria-label="New Task"
    >
      <PlusIcon class="size-4" />
    </button>
  </div>

  <!-- ── Empty state ── -->
  {#if tasks.length === 0}
    <div class="flex flex-1 flex-col items-center justify-center gap-4">
      <p class="text-muted-foreground">No tasks open.</p>
      <Button onclick={openNewTaskDialog}>
        <PlusIcon />
        New Task
      </Button>
    </div>

  {:else if task}
    <!-- ── Compact summary bar ── -->
    <div class="flex shrink-0 items-center gap-3 border-b bg-muted/30 px-4 py-1.5 text-xs text-muted-foreground">
      <span class="font-medium text-foreground">[{task.connectionType}]</span>
      <span>{summaryConnection(task)}</span>
      <span class="text-border">·</span>
      <span>Unit {task.unitId}</span>
      <span class="text-border">·</span>
      <span>{summaryTableType(task)} {task.startAddress}–{Number(task.startAddress) + Number(task.quantity) - 1}</span>
      <span class="text-border">·</span>
      <span>{task.pollIntervalMs} ms</span>
      <span class="ml-auto flex items-center gap-1.5">
        <span class="size-2 shrink-0 rounded-full {stateColor(task)}"></span>
        <span class={task.connectionState === "Error" ? "text-destructive" : ""}>{task.connectionState}</span>
        {#if task.polling}<span class="text-green-600">(polling)</span>{/if}
      </span>
    </div>

    <!-- ── Status bar ── -->
    <div class="grid shrink-0 items-center border-b px-4 py-1.5 text-xs md:grid-cols-6">
      <div><span class="text-muted-foreground">Last OK: </span> {task.lastSuccessTime || "-"}</div>
      <div><span class="text-muted-foreground">RTT: </span> {task.lastRttMs || 0} ms</div>
      <div><span class="text-muted-foreground">Requests: </span> {task.requestCount}</div>
      <div><span class="text-muted-foreground">OK/Err/Timeouts: </span> {task.successCount}/{task.errorCount}/{task.timeoutCount}</div>
      <div class="md:col-span-2 flex justify-end">
        <Button variant="ghost" size="sm" class="h-6 px-2 text-xs" onclick={() => void resetStats(task)}>
          <RotateCcwIcon class="size-3" />
          Reset Stats
        </Button>
      </div>
    </div>

    {#if task.staleSince}
      <div class="shrink-0 border-b px-4 py-1 text-xs text-muted-foreground">
        Data stale since {task.staleSince}
      </div>
    {/if}

    <!-- ── Data table + log ── -->
    <section class="grid flex-1 grid-rows-[1fr_auto] overflow-hidden">
      <div class="overflow-auto px-4 py-2">
        <Table.Root>
          <Table.Header>
            <Table.Row>
              <Table.Head class="w-8"></Table.Head>
              <Table.Head class="w-24">Address</Table.Head>
              <Table.Head class="w-24">Reference</Table.Head>
              {#if isBitTable(task)}
                <Table.Head class="w-24">Value</Table.Head>
              {:else}
                <Table.Head class="w-28">Raw (UInt16)</Table.Head>
                <Table.Head class="w-40">Display Value</Table.Head>
                <Table.Head class="w-36">Format</Table.Head>
              {/if}
              <Table.Head>Note</Table.Head>
              {#if isWritableTable(task)}
                <Table.Head class="w-20 text-right">Write</Table.Head>
              {/if}
            </Table.Row>
          </Table.Header>
          <Table.Body>
            {#each rows(task) as row}
              <Table.Row class={row.consumed ? "opacity-50" : ""}>
                <Table.Cell>
                  {#if !row.consumed && !row.is32}
                    <input
                      class="size-4"
                      type="checkbox"
                      checked={isSelected(task, row)}
                      onchange={(e) => toggleSelected(task, row, e.currentTarget.checked)}
                      aria-label={`Select ${row.reference}`}
                    />
                  {/if}
                </Table.Cell>
                <Table.Cell class="font-mono text-xs">{row.address}</Table.Cell>
                <Table.Cell class="font-mono text-xs">{row.reference}</Table.Cell>

                {#if isBitTable(task)}
                  <Table.Cell class="font-mono text-xs">{row.display}</Table.Cell>
                {:else}
                  <Table.Cell class="font-mono text-xs">{row.consumed ? "-" : row.rawValue}</Table.Cell>
                  <Table.Cell class="font-mono text-xs">{row.display}</Table.Cell>
                  <Table.Cell>
                    {#if row.consumed}
                      <span class="text-xs text-muted-foreground">—</span>
                    {:else}
                      <select
                        class="border-input bg-background h-7 w-full rounded border px-1.5 text-xs shadow-xs outline-none focus-visible:border-ring"
                        value={row.fmt}
                        onchange={(e) => (task.rowFormats = { ...task.rowFormats, [row.address]: e.currentTarget.value })}
                      >
                        {#each FORMAT_OPTIONS as opt}
                          <option value={opt.value}>{opt.label}</option>
                        {/each}
                      </select>
                    {/if}
                  </Table.Cell>
                {/if}

                <Table.Cell>
                  <Input
                    class="h-7 border-transparent text-xs shadow-none"
                    placeholder="Note"
                    value={row.note}
                    oninput={(e) => (task.notes = { ...task.notes, [row.noteAddress]: e.currentTarget.value })}
                  />
                </Table.Cell>

                {#if isWritableTable(task)}
                  <Table.Cell class="text-right">
                    {#if !row.consumed}
                      <Button
                        variant="ghost"
                        size="sm"
                        class="h-7 px-2 text-xs"
                        onclick={() => openWriteDialog(task, row)}
                        disabled={task.busy || task.connectionState !== "Connected"}
                      >
                        <PencilIcon class="size-3" />
                        Write
                      </Button>
                    {/if}
                  </Table.Cell>
                {/if}
              </Table.Row>
            {/each}
          </Table.Body>
        </Table.Root>
      </div>

      <!-- Communication log -->
      <div class="border-t">
        <button
          class="flex w-full items-center justify-between px-4 py-1.5 text-xs font-medium"
          onclick={() => (task.logOpen = !task.logOpen)}
        >
          <span class="flex items-center gap-2"><TerminalIcon class="size-3.5" /> Communication Log</span>
          <span class="text-muted-foreground">{task.logs.length} entries</span>
        </button>
        {#if task.logOpen}
          <div class="max-h-48 overflow-auto border-t bg-muted/30 px-4 py-1.5 font-mono text-xs">
            {#if task.logs.length === 0}
              <div class="py-4 text-center font-sans text-xs text-muted-foreground">No communication yet.</div>
            {:else}
              {#each task.logs as entry}
                <div class="grid gap-2 border-b py-0.5 last:border-0 md:grid-cols-[5rem_4rem_1fr]">
                  <span class="text-muted-foreground">{entry.time}</span>
                  <span class={entry.direction === "ERROR" ? "text-destructive" : ""}>{entry.direction}</span>
                  <span class="break-all">{entry.summary}{entry.hex ? ` - ${entry.hex}` : ""}</span>
                </div>
              {/each}
            {/if}
          </div>
        {/if}
      </div>
    </section>
  {/if}
</main>

<!-- ── New / Edit Task Dialog ── -->
<Dialog.Root bind:open={taskDialogOpen}>
  <Dialog.Content class="sm:max-w-[560px]">
    <Dialog.Header>
      <Dialog.Title>{taskDialogMode === "new" ? "New Task" : "Task Settings"}</Dialog.Title>
    </Dialog.Header>

    {#if taskDialogDraft}
      <div class="space-y-4 py-1 text-sm">
        <!-- Task name -->
        <div>
          <Label class="mb-1" for="dlg-name">Task Name</Label>
          <Input
            id="dlg-name"
            value={taskDialogDraft.name}
            oninput={(e) => {
              taskDialogDraft.name = e.currentTarget.value;
              taskDialogDraft.manualName = e.currentTarget.value.trim() !== generatedName(taskDialogDraft).trim();
            }}
          />
        </div>

        <!-- Connection -->
        <fieldset class="space-y-3 rounded-md border p-3">
          <legend class="px-1 text-xs font-medium text-muted-foreground">Connection</legend>
          <div class="flex gap-4">
            <label class="flex items-center gap-1.5 cursor-pointer">
              <input type="radio" bind:group={taskDialogDraft.connectionType} value="TCP"
                onchange={() => { if (!taskDialogDraft.manualName) taskDialogDraft.name = generatedName(taskDialogDraft); }} />
              Modbus TCP
            </label>
            <label class="flex items-center gap-1.5 cursor-pointer">
              <input type="radio" bind:group={taskDialogDraft.connectionType} value="RTU"
                onchange={() => { refreshSerialPorts(); if (!taskDialogDraft.manualName) taskDialogDraft.name = generatedName(taskDialogDraft); }} />
              Modbus RTU Serial
            </label>
          </div>

          {#if taskDialogDraft.connectionType === "TCP"}
            <div class="grid grid-cols-4 gap-2">
              <div class="col-span-2">
                <Label class="mb-1" for="dlg-host">Host</Label>
                <Input id="dlg-host" bind:value={taskDialogDraft.host}
                  oninput={() => { if (!taskDialogDraft.manualName) taskDialogDraft.name = generatedName(taskDialogDraft); }} />
              </div>
              <div>
                <Label class="mb-1" for="dlg-port">Port</Label>
                <Input id="dlg-port" type="number" min="1" max="65535" bind:value={taskDialogDraft.port} />
              </div>
              <div>
                <Label class="mb-1" for="dlg-unit">Unit ID</Label>
                <Input id="dlg-unit" type="number" min="0" max="255" bind:value={taskDialogDraft.unitId} />
              </div>
              <div>
                <Label class="mb-1" for="dlg-timeout">Timeout ms</Label>
                <Input id="dlg-timeout" type="number" min="1" bind:value={taskDialogDraft.timeoutMs} />
              </div>
            </div>
          {:else}
            <div class="grid grid-cols-4 gap-2">
              <div class="col-span-2">
                <Label class="mb-1" for="dlg-sport">Serial Port</Label>
                <div class="flex gap-1">
                  <Input id="dlg-sport" list="dlg-sport-list" bind:value={taskDialogDraft.serialPort}
                    placeholder="/dev/cu.usbserial or COM3"
                    oninput={() => { if (!taskDialogDraft.manualName) taskDialogDraft.name = generatedName(taskDialogDraft); }} />
                  <datalist id="dlg-sport-list">
                    {#each serialPorts as p}<option value={p}></option>{/each}
                  </datalist>
                  <Button variant="outline" size="icon" class="shrink-0" onclick={refreshSerialPorts} title="Refresh">
                    <RefreshCwIcon class="size-4" />
                  </Button>
                </div>
              </div>
              <div>
                <Label class="mb-1" for="dlg-baud">Baud Rate</Label>
                <select id="dlg-baud" class="border-input bg-background h-9 w-full rounded-md border px-3 text-sm shadow-xs outline-none" bind:value={taskDialogDraft.baudRate}>
                  {#each [2400, 4800, 9600, 19200, 38400, 57600, 115200] as b}<option value={b}>{b}</option>{/each}
                </select>
              </div>
              <div>
                <Label class="mb-1" for="dlg-data">Data Bits</Label>
                <select id="dlg-data" class="border-input bg-background h-9 w-full rounded-md border px-3 text-sm shadow-xs outline-none" bind:value={taskDialogDraft.dataBits}>
                  <option value={7}>7</option><option value={8}>8</option>
                </select>
              </div>
              <div>
                <Label class="mb-1" for="dlg-parity">Parity</Label>
                <select id="dlg-parity" class="border-input bg-background h-9 w-full rounded-md border px-3 text-sm shadow-xs outline-none" bind:value={taskDialogDraft.parity}>
                  <option value="N">None</option><option value="E">Even</option><option value="O">Odd</option>
                </select>
              </div>
              <div>
                <Label class="mb-1" for="dlg-stop">Stop Bits</Label>
                <select id="dlg-stop" class="border-input bg-background h-9 w-full rounded-md border px-3 text-sm shadow-xs outline-none" bind:value={taskDialogDraft.stopBits}>
                  <option value={1}>1</option><option value={2}>2</option>
                </select>
              </div>
              <div>
                <Label class="mb-1" for="dlg-rtu-unit">Unit ID</Label>
                <Input id="dlg-rtu-unit" type="number" min="1" max="247" bind:value={taskDialogDraft.unitId} />
              </div>
              <div>
                <Label class="mb-1" for="dlg-rtu-timeout">Timeout ms</Label>
                <Input id="dlg-rtu-timeout" type="number" min="1" bind:value={taskDialogDraft.timeoutMs} />
              </div>
            </div>
          {/if}
        </fieldset>

        <!-- Register table -->
        <fieldset class="space-y-2 rounded-md border p-3">
          <legend class="px-1 text-xs font-medium text-muted-foreground">Register Table</legend>
          <div class="grid grid-cols-3 gap-2">
            <div>
              <Label class="mb-1" for="dlg-table">Type</Label>
              <select id="dlg-table" class="border-input bg-background h-9 w-full rounded-md border px-3 text-sm shadow-xs outline-none" bind:value={taskDialogDraft.tableType}
                onchange={() => { if (!taskDialogDraft.manualName) taskDialogDraft.name = generatedName(taskDialogDraft); }}>
                <option value="coils">Coils</option>
                <option value="discrete">Discrete Inputs</option>
                <option value="holding">Holding Registers</option>
                <option value="input">Input Registers</option>
              </select>
            </div>
            <div>
              <Label class="mb-1" for="dlg-start">Start Address</Label>
              <Input id="dlg-start" type="number" min="0" max="65535" bind:value={taskDialogDraft.startAddress}
                oninput={() => { if (!taskDialogDraft.manualName) taskDialogDraft.name = generatedName(taskDialogDraft); }} />
            </div>
            <div>
              <Label class="mb-1" for="dlg-qty">Quantity</Label>
              <Input id="dlg-qty" type="number" min="1" bind:value={taskDialogDraft.quantity}
                oninput={() => { if (!taskDialogDraft.manualName) taskDialogDraft.name = generatedName(taskDialogDraft); }} />
            </div>
          </div>
        </fieldset>

        <!-- Polling -->
        <fieldset class="space-y-2 rounded-md border p-3">
          <legend class="px-1 text-xs font-medium text-muted-foreground">Polling</legend>
          <div class="grid grid-cols-2 gap-2">
            <div>
              <Label class="mb-1" for="dlg-interval">Interval ms</Label>
              <Input id="dlg-interval" type="number" min="100" bind:value={taskDialogDraft.pollIntervalMs} />
            </div>
            <div>
              <Label class="mb-1" for="dlg-logmode">Log Mode</Label>
              <select id="dlg-logmode" class="border-input bg-background h-9 w-full rounded-md border px-3 text-sm shadow-xs outline-none" bind:value={taskDialogDraft.logMode}>
                <option>Requests + Errors</option>
                <option>Errors Only</option>
              </select>
            </div>
          </div>
        </fieldset>
      </div>
    {/if}

    <Dialog.Footer>
      <Button variant="outline" onclick={() => (taskDialogOpen = false)}>Cancel</Button>
      <Button onclick={confirmTaskDialog}>{taskDialogMode === "new" ? "Create Task" : "Save Changes"}</Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>

<!-- ── Write Confirmation Dialog ── -->
{#if task}
  <Dialog.Root bind:open={task.writeDialogOpen}>
    <Dialog.Content class="sm:max-w-[520px]">
      <Dialog.Header>
        <Dialog.Title>Confirm Write</Dialog.Title>
        <Dialog.Description>Review the target and value before sending the write request.</Dialog.Description>
      </Dialog.Header>

      {#if task.pendingWrite}
        <div class="grid gap-3 py-2 text-sm">
          <div class="grid grid-cols-2 gap-3">
            <div><div class="text-muted-foreground">Unit ID</div><div class="font-medium">{task.unitId}</div></div>
            <div><div class="text-muted-foreground">Function</div><div class="font-medium">{writeSummary(task)}</div></div>
            <div><div class="text-muted-foreground">Address</div><div class="font-mono">{task.pendingWrite.address}</div></div>
            <div><div class="text-muted-foreground">Reference</div><div class="font-mono">{task.pendingWrite.reference}</div></div>
            <div><div class="text-muted-foreground">Current Value</div><div class="font-mono">{task.pendingWrite.current || "-"}</div></div>
          </div>

          <div>
            <Label for="write-val" class="mb-1">New Value</Label>
            {#if task.pendingWrite.multiple}
              <div class="mt-2 max-h-64 space-y-2 overflow-auto">
                {#each task.pendingWrite.rows as row, index}
                  <div class="grid grid-cols-[6rem_1fr] items-center gap-2">
                    <div class="font-mono text-xs text-muted-foreground">{row.reference}</div>
                    {#if task.tableType === "coils"}
                      <select
                        class="border-input bg-background h-9 w-full rounded-md border px-3 text-sm shadow-xs outline-none"
                        value={task.writeValues[index]}
                        onchange={(e) => (task.writeValues = task.writeValues.map((v, i) => (i === index ? e.currentTarget.value : v)))}
                      ><option>ON</option><option>OFF</option></select>
                    {:else}
                      <Input value={task.writeValues[index]} oninput={(e) => (task.writeValues = task.writeValues.map((v, i) => (i === index ? e.currentTarget.value : v)))} placeholder="0-65535" />
                    {/if}
                  </div>
                {/each}
              </div>
            {:else if task.tableType === "coils"}
              <select id="write-val" class="border-input bg-background h-9 w-full rounded-md border px-3 text-sm shadow-xs outline-none" bind:value={task.writeValue}>
                <option>ON</option><option>OFF</option>
              </select>
            {:else}
              <Input id="write-val" bind:value={task.writeValue}
                placeholder={is32Fmt(task.pendingWrite.fmt) ? `${task.pendingWrite.fmt} value` : "0-65535 or 0x0000-0xFFFF"} />
            {/if}
          </div>

          {#if is32Fmt(task.pendingWrite?.fmt) && !task.pendingWrite.multiple}
            {@const regs = registersFrom32Input(task.pendingWrite.fmt, task.writeValue)}
            <div>
              <div class="text-muted-foreground">Underlying UInt16 Values</div>
              <div class="font-mono">{regs ? `${regs[0]}, ${regs[1]}` : "-"}</div>
            </div>
          {/if}
        </div>
      {/if}

      <Dialog.Footer>
        <Button variant="outline" onclick={() => (task.writeDialogOpen = false)} disabled={task.writeBusy}>Cancel</Button>
        <Button onclick={() => void confirmWrite(task)} disabled={task.writeBusy || task.connectionState !== "Connected"}>
          <PencilIcon />
          Write
        </Button>
      </Dialog.Footer>
    </Dialog.Content>
  </Dialog.Root>
{/if}

<!-- ── About Dialog ── -->
<Dialog.Root bind:open={aboutOpen}>
  <Dialog.Content class="sm:max-w-[380px]">
    <Dialog.Header>
      <div class="flex items-center gap-4 pb-1">
        <img src="/logo.png" alt="ModbusDesktop" class="size-16 shrink-0 rounded-xl" />
        <div>
          <Dialog.Title class="text-lg">ModbusDesktop</Dialog.Title>
          {#if appVersion}
            <p class="text-sm text-muted-foreground">Version {appVersion}</p>
          {/if}
          <Dialog.Description class="mt-0.5">A cross-platform Modbus master debugging tool.</Dialog.Description>
        </div>
      </div>
    </Dialog.Header>
    <div class="space-y-2 py-1 text-sm text-muted-foreground">
      <p>Supports Modbus TCP and RTU Serial (master/client mode). Multiple tasks can share one serial port with different Unit IDs.</p>
      <p>Keyboard shortcuts:</p>
      <div class="mt-1 space-y-1 rounded-md bg-muted p-3 font-mono text-xs">
        <div>⌘N — New Task</div>
        <div>⌘W — Close Task</div>
        <div>⌘R — Read Once</div>
        <div>⌘↵ — Connect / Disconnect</div>
        <div>Space — Start / Stop Poll</div>
        <div>⌘C — Copy selected rows as TSV</div>
      </div>
    </div>
    <Dialog.Footer>
      <Button onclick={() => (aboutOpen = false)}>Close</Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>
