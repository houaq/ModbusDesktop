package main

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	"ModbusDesktop/internal/modbus"
)

const Version = "0.1.0"

// App is the Wails application struct bound to the frontend.
type App struct {
	ctx     context.Context
	mu      sync.Mutex
	tasks   map[string]*taskConn
	rtuPool map[string]*rtuEntry // key = rtuKey(port, baud, data, parity, stop)
}

// rtuEntry tracks a shared RTU transport and how many tasks are using it.
type rtuEntry struct {
	transport *modbus.RTUTransport
	refCount  int
}

// taskConn holds a per-task connection and runtime statistics.
type taskConn struct {
	mu        sync.Mutex
	tcp       *modbus.TCPClient
	rtuClient *modbus.RTUClient
	rtuKey    string // non-empty when RTU is connected; identifies the rtuPool entry
	state     taskRuntimeState
}

// modbusClient is the common interface for both TCP and RTU clients.
type modbusClient interface {
	ReadHoldingRegisters(uint16, uint16) (modbus.ReadResult, error)
	ReadInputRegisters(uint16, uint16) (modbus.ReadResult, error)
	ReadCoils(uint16, uint16) (modbus.ReadBitsResult, error)
	ReadDiscreteInputs(uint16, uint16) (modbus.ReadBitsResult, error)
	WriteSingleCoil(uint16, bool) (modbus.WriteResult, error)
	WriteSingleRegister(uint16, uint16) (modbus.WriteResult, error)
	WriteMultipleCoils(uint16, []bool) (modbus.WriteResult, error)
	WriteMultipleRegisters(uint16, []uint16) (modbus.WriteResult, error)
}

type taskRuntimeState struct {
	ConnectionState string `json:"connectionState"`
	LastResult      string `json:"lastResult"`
	LastSuccessTime string `json:"lastSuccessTime"`
	LastRTTMS       int64  `json:"lastRttMs"`
	RequestCount    int    `json:"requestCount"`
	SuccessCount    int    `json:"successCount"`
	ErrorCount      int    `json:"errorCount"`
	TimeoutCount    int    `json:"timeoutCount"`
}

type TCPConnectRequest struct {
	Host      string `json:"host"`
	Port      int    `json:"port"`
	UnitID    int    `json:"unitId"`
	TimeoutMS int    `json:"timeoutMs"`
}

type RTUConnectRequest struct {
	Port      string `json:"port"`
	BaudRate  int    `json:"baudRate"`
	DataBits  int    `json:"dataBits"`
	Parity    string `json:"parity"`
	StopBits  int    `json:"stopBits"`
	UnitID    int    `json:"unitId"`
	TimeoutMS int    `json:"timeoutMs"`
}

type ReadHoldingRequest struct {
	StartAddress int `json:"startAddress"`
	Quantity     int `json:"quantity"`
}

type ActionResponse struct {
	OK      bool             `json:"ok"`
	Message string           `json:"message"`
	State   taskRuntimeState `json:"state"`
}

type ReadHoldingResponse struct {
	OK     bool             `json:"ok"`
	Error  string           `json:"error"`
	TXHex  string           `json:"txHex"`
	RXHex  string           `json:"rxHex"`
	Values []uint16         `json:"values"`
	RTTMS  int64            `json:"rttMs"`
	State  taskRuntimeState `json:"state"`
}

type ReadBitsResponse struct {
	OK     bool             `json:"ok"`
	Error  string           `json:"error"`
	TXHex  string           `json:"txHex"`
	RXHex  string           `json:"rxHex"`
	Values []bool           `json:"values"`
	RTTMS  int64            `json:"rttMs"`
	State  taskRuntimeState `json:"state"`
}

type WriteSingleCoilRequest struct {
	Address int  `json:"address"`
	Value   bool `json:"value"`
}

type WriteSingleRegisterRequest struct {
	Address int    `json:"address"`
	Value   string `json:"value"`
}

type WriteMultipleCoilsRequest struct {
	StartAddress int    `json:"startAddress"`
	Values       []bool `json:"values"`
}

type WriteMultipleRegistersRequest struct {
	StartAddress int   `json:"startAddress"`
	Values       []int `json:"values"`
}

type WriteResponse struct {
	OK    bool             `json:"ok"`
	Error string           `json:"error"`
	TXHex string           `json:"txHex"`
	RXHex string           `json:"rxHex"`
	RTTMS int64            `json:"rttMs"`
	State taskRuntimeState `json:"state"`
}

func NewApp() *App {
	return &App{
		tasks:   make(map[string]*taskConn),
		rtuPool: make(map[string]*rtuEntry),
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// GetVersion returns the application version string.
func (a *App) GetVersion() string {
	return Version
}

// rtuKey builds the pool lookup key from connection parameters.
func rtuKey(port string, baudRate, dataBits int, parity string, stopBits int) string {
	return fmt.Sprintf("%s:%d:%d:%s:%d", port, baudRate, dataBits, parity, stopBits)
}

// getOrCreate returns the taskConn for the given taskID, creating one if needed.
func (a *App) getOrCreate(taskID string) *taskConn {
	a.mu.Lock()
	defer a.mu.Unlock()
	if conn, ok := a.tasks[taskID]; ok {
		return conn
	}
	conn := &taskConn{
		state: taskRuntimeState{
			ConnectionState: "Disconnected",
			LastResult:      "Idle",
		},
	}
	a.tasks[taskID] = conn
	return conn
}

// releaseRTU decrements the refcount for a task's RTU transport, closing it if no longer needed.
// Must be called with conn.mu held.
func (a *App) releaseRTU(conn *taskConn) {
	if conn.rtuKey == "" {
		return
	}
	key := conn.rtuKey
	conn.rtuClient = nil
	conn.rtuKey = ""

	a.mu.Lock()
	entry, ok := a.rtuPool[key]
	if ok {
		entry.refCount--
		if entry.refCount <= 0 {
			delete(a.rtuPool, key)
			a.mu.Unlock()
			_ = entry.transport.Close()
			return
		}
	}
	a.mu.Unlock()
}

// CloseTask disconnects and removes the task from the backend.
func (a *App) CloseTask(taskID string) {
	a.mu.Lock()
	conn, ok := a.tasks[taskID]
	if ok {
		delete(a.tasks, taskID)
	}
	a.mu.Unlock()

	if conn == nil {
		return
	}
	conn.mu.Lock()
	tcp := conn.tcp
	conn.tcp = nil
	a.releaseRTU(conn)
	conn.mu.Unlock()

	if tcp != nil {
		_ = tcp.Close()
	}
}

func (a *App) ConnectTCP(taskID string, req TCPConnectRequest) ActionResponse {
	host := strings.TrimSpace(req.Host)
	if host == "" {
		return a.taskActionError(taskID, "Host is required")
	}
	if req.Port <= 0 || req.Port > 65535 {
		return a.taskActionError(taskID, "Port must be 1-65535")
	}
	if req.UnitID < 0 || req.UnitID > 255 {
		return a.taskActionError(taskID, "Unit ID must be 0-255")
	}
	if req.TimeoutMS <= 0 {
		req.TimeoutMS = 1000
	}

	conn := a.getOrCreate(taskID)
	conn.mu.Lock()
	conn.state.ConnectionState = "Connecting"
	conn.state.LastResult = "Connecting"
	conn.mu.Unlock()

	client, err := modbus.DialTCP(
		fmt.Sprintf("%s:%d", host, req.Port),
		byte(req.UnitID),
		time.Duration(req.TimeoutMS)*time.Millisecond,
	)
	if err != nil {
		conn.mu.Lock()
		conn.state.ConnectionState = "Error"
		conn.state.LastResult = err.Error()
		state := conn.state
		conn.mu.Unlock()
		return ActionResponse{OK: false, Message: err.Error(), State: state}
	}

	conn.mu.Lock()
	if conn.tcp != nil {
		_ = conn.tcp.Close()
	}
	a.releaseRTU(conn)
	conn.tcp = client
	conn.state.ConnectionState = "Connected"
	conn.state.LastResult = "Connected"
	state := conn.state
	conn.mu.Unlock()

	return ActionResponse{OK: true, Message: "Connected", State: state}
}

func (a *App) ConnectRTU(taskID string, req RTUConnectRequest) ActionResponse {
	port := strings.TrimSpace(req.Port)
	if port == "" {
		return a.taskActionError(taskID, "Serial port is required")
	}
	if req.UnitID < 1 || req.UnitID > 247 {
		return a.taskActionError(taskID, "Unit ID must be 1-247 for RTU")
	}
	if req.TimeoutMS <= 0 {
		req.TimeoutMS = 1000
	}
	if req.BaudRate <= 0 {
		req.BaudRate = 9600
	}
	if req.DataBits <= 0 {
		req.DataBits = 8
	}
	if req.StopBits <= 0 {
		req.StopBits = 1
	}

	key := rtuKey(port, req.BaudRate, req.DataBits, req.Parity, req.StopBits)

	// Check for port conflict (same port, different settings).
	a.mu.Lock()
	for existingKey := range a.rtuPool {
		existingPort, _, _ := strings.Cut(existingKey, ":")
		if existingPort == port && existingKey != key {
			a.mu.Unlock()
			return a.taskActionError(taskID,
				fmt.Sprintf("Port %s is already open with different serial settings. Disconnect the other task first.", port))
		}
	}

	var transport *modbus.RTUTransport
	entry, exists := a.rtuPool[key]
	if exists {
		entry.refCount++
		transport = entry.transport
	}
	a.mu.Unlock()

	if !exists {
		// Open the serial port outside the lock.
		conn := a.getOrCreate(taskID)
		conn.mu.Lock()
		conn.state.ConnectionState = "Connecting"
		conn.state.LastResult = "Connecting"
		conn.mu.Unlock()

		var err error
		transport, err = modbus.OpenRTUTransport(modbus.RTUMode{
			Port:     port,
			BaudRate: req.BaudRate,
			DataBits: req.DataBits,
			Parity:   req.Parity,
			StopBits: req.StopBits,
		})
		if err != nil {
			conn.mu.Lock()
			conn.state.ConnectionState = "Error"
			conn.state.LastResult = err.Error()
			state := conn.state
			conn.mu.Unlock()
			return ActionResponse{OK: false, Message: err.Error(), State: state}
		}

		a.mu.Lock()
		// Check again in case another goroutine beat us.
		if existing, ok := a.rtuPool[key]; ok {
			existing.refCount++
			transport.Close() // discard duplicate
			transport = existing.transport
		} else {
			a.rtuPool[key] = &rtuEntry{transport: transport, refCount: 1}
		}
		a.mu.Unlock()
	}

	rtuClient := modbus.NewRTUClient(transport, byte(req.UnitID), time.Duration(req.TimeoutMS)*time.Millisecond)

	conn := a.getOrCreate(taskID)
	conn.mu.Lock()
	if conn.tcp != nil {
		_ = conn.tcp.Close()
		conn.tcp = nil
	}
	a.releaseRTU(conn)
	conn.rtuClient = rtuClient
	conn.rtuKey = key
	conn.state.ConnectionState = "Connected"
	conn.state.LastResult = "Connected"
	state := conn.state
	conn.mu.Unlock()

	return ActionResponse{OK: true, Message: "Connected", State: state}
}

func (a *App) DisconnectTask(taskID string) ActionResponse {
	conn := a.getOrCreate(taskID)
	conn.mu.Lock()
	tcp := conn.tcp
	conn.tcp = nil
	a.releaseRTU(conn)
	conn.state.ConnectionState = "Disconnected"
	conn.state.LastResult = "Disconnected"
	state := conn.state
	conn.mu.Unlock()

	if tcp != nil {
		_ = tcp.Close()
	}
	return ActionResponse{OK: true, Message: "Disconnected", State: state}
}

func (a *App) ReadHoldingRegisters(taskID string, req ReadHoldingRequest) ReadHoldingResponse {
	return a.readRegisters(taskID, req, func(c modbusClient, s uint16, q uint16) (modbus.ReadResult, error) {
		return c.ReadHoldingRegisters(s, q)
	})
}

func (a *App) ReadInputRegisters(taskID string, req ReadHoldingRequest) ReadHoldingResponse {
	return a.readRegisters(taskID, req, func(c modbusClient, s uint16, q uint16) (modbus.ReadResult, error) {
		return c.ReadInputRegisters(s, q)
	})
}

func (a *App) ReadCoils(taskID string, req ReadHoldingRequest) ReadBitsResponse {
	return a.readBits(taskID, req, func(c modbusClient, s uint16, q uint16) (modbus.ReadBitsResult, error) {
		return c.ReadCoils(s, q)
	})
}

func (a *App) ReadDiscreteInputs(taskID string, req ReadHoldingRequest) ReadBitsResponse {
	return a.readBits(taskID, req, func(c modbusClient, s uint16, q uint16) (modbus.ReadBitsResult, error) {
		return c.ReadDiscreteInputs(s, q)
	})
}

func (a *App) WriteSingleCoil(taskID string, req WriteSingleCoilRequest) WriteResponse {
	if req.Address < 0 || req.Address > 65535 {
		return a.taskWriteError(taskID, errors.New("Address must be 0-65535"), nil, 0)
	}
	return a.writeSingle(taskID, func(c modbusClient) (modbus.WriteResult, error) {
		return c.WriteSingleCoil(uint16(req.Address), req.Value)
	})
}

func (a *App) WriteSingleRegister(taskID string, req WriteSingleRegisterRequest) WriteResponse {
	if req.Address < 0 || req.Address > 65535 {
		return a.taskWriteError(taskID, errors.New("Address must be 0-65535"), nil, 0)
	}
	rawValue := strings.TrimSpace(req.Value)
	if rawValue == "" {
		return a.taskWriteError(taskID, errors.New("Value is required"), nil, 0)
	}
	value, err := strconv.ParseUint(rawValue, 0, 16)
	if err != nil {
		return a.taskWriteError(taskID, errors.New("Value must be 0-65535 or 0x0000-0xFFFF"), nil, 0)
	}
	return a.writeSingle(taskID, func(c modbusClient) (modbus.WriteResult, error) {
		return c.WriteSingleRegister(uint16(req.Address), uint16(value))
	})
}

func (a *App) WriteMultipleCoils(taskID string, req WriteMultipleCoilsRequest) WriteResponse {
	if req.StartAddress < 0 || req.StartAddress > 65535 {
		return a.taskWriteError(taskID, errors.New("Start Address must be 0-65535"), nil, 0)
	}
	if len(req.Values) < 1 || len(req.Values) > 1968 {
		return a.taskWriteError(taskID, errors.New("Quantity must be 1-1968"), nil, 0)
	}
	values := append([]bool(nil), req.Values...)
	return a.writeSingle(taskID, func(c modbusClient) (modbus.WriteResult, error) {
		return c.WriteMultipleCoils(uint16(req.StartAddress), values)
	})
}

func (a *App) WriteMultipleRegisters(taskID string, req WriteMultipleRegistersRequest) WriteResponse {
	if req.StartAddress < 0 || req.StartAddress > 65535 {
		return a.taskWriteError(taskID, errors.New("Start Address must be 0-65535"), nil, 0)
	}
	if len(req.Values) < 1 || len(req.Values) > 123 {
		return a.taskWriteError(taskID, errors.New("Quantity must be 1-123"), nil, 0)
	}
	values := make([]uint16, len(req.Values))
	for i, v := range req.Values {
		if v < 0 || v > 65535 {
			return a.taskWriteError(taskID, errors.New("Each value must be 0-65535"), nil, 0)
		}
		values[i] = uint16(v)
	}
	return a.writeSingle(taskID, func(c modbusClient) (modbus.WriteResult, error) {
		return c.WriteMultipleRegisters(uint16(req.StartAddress), values)
	})
}

func (a *App) GetRuntimeState(taskID string) taskRuntimeState {
	conn := a.getOrCreate(taskID)
	conn.mu.Lock()
	defer conn.mu.Unlock()
	return conn.state
}

func (a *App) ResetStats(taskID string) taskRuntimeState {
	conn := a.getOrCreate(taskID)
	conn.mu.Lock()
	defer conn.mu.Unlock()
	conn.state.RequestCount = 0
	conn.state.SuccessCount = 0
	conn.state.ErrorCount = 0
	conn.state.TimeoutCount = 0
	conn.state.LastRTTMS = 0
	conn.state.LastSuccessTime = ""
	conn.state.LastResult = "Stats reset"
	return conn.state
}

func (a *App) GetSerialPorts() []string {
	ports, err := modbus.GetSerialPorts()
	if err != nil {
		return nil
	}
	return ports
}

// --- internal helpers ---

func (a *App) activeClient(conn *taskConn) modbusClient {
	if conn.tcp != nil {
		return conn.tcp
	}
	if conn.rtuClient != nil {
		return conn.rtuClient
	}
	return nil
}

func (a *App) readRegisters(taskID string, req ReadHoldingRequest, read func(modbusClient, uint16, uint16) (modbus.ReadResult, error)) ReadHoldingResponse {
	if req.StartAddress < 0 || req.StartAddress > 65535 {
		return a.readError(taskID, errors.New("Start Address must be 0-65535"), nil, 0)
	}
	if req.Quantity < 1 || req.Quantity > 125 {
		return a.readError(taskID, errors.New("Quantity must be 1-125"), nil, 0)
	}

	conn := a.getOrCreate(taskID)
	conn.mu.Lock()
	client := a.activeClient(conn)
	if client == nil || conn.state.ConnectionState != "Connected" {
		conn.mu.Unlock()
		return a.readError(taskID, errors.New("Connect before reading"), nil, 0)
	}
	conn.state.RequestCount++
	conn.mu.Unlock()

	result, err := read(client, uint16(req.StartAddress), uint16(req.Quantity))
	if err != nil {
		return a.readError(taskID, err, &result.Trace, result.RTT.Milliseconds())
	}

	conn.mu.Lock()
	conn.state.SuccessCount++
	conn.state.LastRTTMS = result.RTT.Milliseconds()
	conn.state.LastSuccessTime = time.Now().Format("15:04:05")
	conn.state.LastResult = "Read OK"
	state := conn.state
	conn.mu.Unlock()

	return ReadHoldingResponse{
		OK:     true,
		TXHex:  strings.ToUpper(hex.EncodeToString(result.Trace.TX)),
		RXHex:  strings.ToUpper(hex.EncodeToString(result.Trace.RX)),
		Values: result.Values,
		RTTMS:  result.RTT.Milliseconds(),
		State:  state,
	}
}

func (a *App) readBits(taskID string, req ReadHoldingRequest, read func(modbusClient, uint16, uint16) (modbus.ReadBitsResult, error)) ReadBitsResponse {
	if req.StartAddress < 0 || req.StartAddress > 65535 {
		return a.readBitsError(taskID, errors.New("Start Address must be 0-65535"), nil, 0)
	}
	if req.Quantity < 1 || req.Quantity > 2000 {
		return a.readBitsError(taskID, errors.New("Quantity must be 1-2000"), nil, 0)
	}

	conn := a.getOrCreate(taskID)
	conn.mu.Lock()
	client := a.activeClient(conn)
	if client == nil || conn.state.ConnectionState != "Connected" {
		conn.mu.Unlock()
		return a.readBitsError(taskID, errors.New("Connect before reading"), nil, 0)
	}
	conn.state.RequestCount++
	conn.mu.Unlock()

	result, err := read(client, uint16(req.StartAddress), uint16(req.Quantity))
	if err != nil {
		return a.readBitsError(taskID, err, &result.Trace, result.RTT.Milliseconds())
	}

	conn.mu.Lock()
	conn.state.SuccessCount++
	conn.state.LastRTTMS = result.RTT.Milliseconds()
	conn.state.LastSuccessTime = time.Now().Format("15:04:05")
	conn.state.LastResult = "Read OK"
	state := conn.state
	conn.mu.Unlock()

	return ReadBitsResponse{
		OK:     true,
		TXHex:  strings.ToUpper(hex.EncodeToString(result.Trace.TX)),
		RXHex:  strings.ToUpper(hex.EncodeToString(result.Trace.RX)),
		Values: result.Values,
		RTTMS:  result.RTT.Milliseconds(),
		State:  state,
	}
}

func (a *App) writeSingle(taskID string, write func(modbusClient) (modbus.WriteResult, error)) WriteResponse {
	conn := a.getOrCreate(taskID)
	conn.mu.Lock()
	client := a.activeClient(conn)
	if client == nil || conn.state.ConnectionState != "Connected" {
		conn.mu.Unlock()
		return a.taskWriteError(taskID, errors.New("Connect before writing"), nil, 0)
	}
	conn.state.RequestCount++
	conn.mu.Unlock()

	result, err := write(client)
	if err != nil {
		return a.taskWriteError(taskID, err, &result.Trace, result.RTT.Milliseconds())
	}

	conn.mu.Lock()
	conn.state.SuccessCount++
	conn.state.LastRTTMS = result.RTT.Milliseconds()
	conn.state.LastSuccessTime = time.Now().Format("15:04:05")
	conn.state.LastResult = "Write OK"
	state := conn.state
	conn.mu.Unlock()

	return WriteResponse{
		OK:    true,
		TXHex: strings.ToUpper(hex.EncodeToString(result.Trace.TX)),
		RXHex: strings.ToUpper(hex.EncodeToString(result.Trace.RX)),
		RTTMS: result.RTT.Milliseconds(),
		State: state,
	}
}

func (a *App) taskActionError(taskID string, message string) ActionResponse {
	conn := a.getOrCreate(taskID)
	conn.mu.Lock()
	defer conn.mu.Unlock()
	conn.state.LastResult = message
	return ActionResponse{OK: false, Message: message, State: conn.state}
}

func (a *App) readError(taskID string, err error, trace *modbus.Trace, rttMS int64) ReadHoldingResponse {
	var txHex, rxHex string
	if trace != nil {
		txHex = strings.ToUpper(hex.EncodeToString(trace.TX))
		rxHex = strings.ToUpper(hex.EncodeToString(trace.RX))
	}

	conn := a.getOrCreate(taskID)
	conn.mu.Lock()
	conn.state.LastResult = err.Error()
	conn.state.LastRTTMS = rttMS

	var netErr net.Error
	var exception modbus.ExceptionError
	isTimeout := errors.As(err, &netErr) && netErr.Timeout()
	if isTimeout {
		conn.state.TimeoutCount++
	} else {
		conn.state.ErrorCount++
	}
	if errors.As(err, &exception) {
		conn.state.LastResult = exception.Error()
	} else if isConnectionBrokenError(err, isTimeout) {
		conn.state.ConnectionState = "Error"
	}

	state := conn.state
	conn.mu.Unlock()

	return ReadHoldingResponse{
		OK:    false,
		Error: state.LastResult,
		TXHex: txHex,
		RXHex: rxHex,
		RTTMS: rttMS,
		State: state,
	}
}

func (a *App) readBitsError(taskID string, err error, trace *modbus.Trace, rttMS int64) ReadBitsResponse {
	r := a.readError(taskID, err, trace, rttMS)
	return ReadBitsResponse{OK: r.OK, Error: r.Error, TXHex: r.TXHex, RXHex: r.RXHex, RTTMS: r.RTTMS, State: r.State}
}

func (a *App) taskWriteError(taskID string, err error, trace *modbus.Trace, rttMS int64) WriteResponse {
	r := a.readError(taskID, err, trace, rttMS)
	return WriteResponse{OK: r.OK, Error: r.Error, TXHex: r.TXHex, RXHex: r.RXHex, RTTMS: r.RTTMS, State: r.State}
}

func isConnectionBrokenError(err error, isTimeout bool) bool {
	if isTimeout {
		return false
	}
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, net.ErrClosed) {
		return true
	}
	var netErr net.Error
	return errors.As(err, &netErr)
}
