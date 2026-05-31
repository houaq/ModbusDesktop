package modbus

import (
	"fmt"
	"sync"
	"time"

	"go.bug.st/serial"
)

// RTUMode holds the serial port configuration for opening an RTU transport.
type RTUMode struct {
	Port     string
	BaudRate int
	DataBits int
	Parity   string // "N", "E", "O"
	StopBits int    // 1 or 2
}

// RTUTransport owns the physical serial port and serializes all requests.
// Multiple RTUClient instances may share one RTUTransport (different Unit IDs).
type RTUTransport struct {
	reqMu sync.Mutex // one request at a time across all clients
	mu    sync.Mutex // protects port field
	port  serial.Port
}

// OpenRTUTransport opens the serial port described by mode.
func OpenRTUTransport(mode RTUMode) (*RTUTransport, error) {
	if mode.BaudRate <= 0 {
		mode.BaudRate = 9600
	}
	if mode.DataBits <= 0 {
		mode.DataBits = 8
	}
	if mode.StopBits <= 0 {
		mode.StopBits = 1
	}

	m := &serial.Mode{
		BaudRate: mode.BaudRate,
		DataBits: mode.DataBits,
		Parity:   parseParity(mode.Parity),
		StopBits: parseStopBits(mode.StopBits),
	}

	port, err := serial.Open(mode.Port, m)
	if err != nil {
		return nil, fmt.Errorf("open serial port: %w", err)
	}

	return &RTUTransport{port: port}, nil
}

// Close closes the underlying serial port.
func (t *RTUTransport) Close() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.port == nil {
		return nil
	}
	err := t.port.Close()
	t.port = nil
	return err
}

// roundTrip sends an RTU request and reads the response.
// unitID and timeout are passed per-request to support multiple clients on one transport.
func (t *RTUTransport) roundTrip(pdu []byte, unitID byte, timeout time.Duration) (Trace, time.Duration, []byte, error) {
	t.reqMu.Lock()
	defer t.reqMu.Unlock()

	t.mu.Lock()
	port := t.port
	t.mu.Unlock()

	if port == nil {
		return Trace{}, 0, nil, fmt.Errorf("not connected")
	}

	// Build ADU: [unitID 1B] [PDU N bytes] [CRC_lo 1B] [CRC_hi 1B]
	adu := make([]byte, 1+len(pdu)+2)
	adu[0] = unitID
	copy(adu[1:], pdu)
	crc := crc16(adu[:1+len(pdu)])
	adu[1+len(pdu)] = byte(crc & 0xFF)
	adu[1+len(pdu)+1] = byte(crc >> 8)

	if err := port.SetReadTimeout(timeout); err != nil {
		return Trace{TX: adu}, 0, nil, fmt.Errorf("set timeout: %w", err)
	}

	started := time.Now()
	_ = port.ResetInputBuffer()

	if _, err := port.Write(adu); err != nil {
		return Trace{TX: adu}, 0, nil, fmt.Errorf("write: %w", err)
	}

	// Read first 3 bytes to determine total frame length.
	head := make([]byte, 3)
	if _, err := rtuReadFull(port, head); err != nil {
		return Trace{TX: adu, RX: head}, time.Since(started), nil, fmt.Errorf("read header: %w", err)
	}

	fc := head[1]
	var totalADU int
	if fc&0x80 != 0 {
		totalADU = 5 // exception: unitID + FC|0x80 + code + 2 CRC
	} else {
		totalADU = expectedResponseLength(fc, head[2])
	}
	if totalADU < 5 {
		totalADU = 5
	}

	rest := make([]byte, totalADU-3)
	if _, err := rtuReadFull(port, rest); err != nil {
		rx := append(append([]byte{}, head...), rest...)
		return Trace{TX: adu, RX: rx}, time.Since(started), nil, fmt.Errorf("read body: %w", err)
	}

	rx := append(append([]byte{}, head...), rest...)
	rtt := time.Since(started)

	if len(rx) < 2 {
		return Trace{TX: adu, RX: rx}, rtt, nil, fmt.Errorf("response too short")
	}
	respCRC := uint16(rx[len(rx)-1])<<8 | uint16(rx[len(rx)-2])
	calcCRC := crc16(rx[:len(rx)-2])
	if respCRC != calcCRC {
		return Trace{TX: adu, RX: rx}, rtt, nil, fmt.Errorf("CRC mismatch: got 0x%04X, want 0x%04X", respCRC, calcCRC)
	}
	if rx[0] != unitID {
		return Trace{TX: adu, RX: rx}, rtt, nil, fmt.Errorf("unexpected unit ID %d in response", rx[0])
	}

	return Trace{TX: adu, RX: rx}, rtt, rx[1 : len(rx)-2], nil
}

// expectedResponseLength returns total ADU byte count given the FC and third response byte.
func expectedResponseLength(fc, thirdByte byte) int {
	switch fc {
	case FunctionReadCoils, FunctionReadDiscreteInputs,
		FunctionReadHoldingRegisters, FunctionReadInputRegisters:
		return 1 + 1 + 1 + int(thirdByte) + 2
	case FunctionWriteSingleCoil, FunctionWriteSingleRegister,
		FunctionWriteMultipleCoils, FunctionWriteMultipleRegisters:
		return 8
	default:
		return 5
	}
}

func rtuReadFull(port serial.Port, buf []byte) (int, error) {
	total := 0
	for total < len(buf) {
		n, err := port.Read(buf[total:])
		total += n
		if err != nil {
			return total, err
		}
	}
	return total, nil
}

// ---

// RTUClient is a logical Modbus RTU client on a shared transport with a fixed Unit ID.
type RTUClient struct {
	transport *RTUTransport
	unitID    byte
	timeout   time.Duration
}

// NewRTUClient creates a client using an already-opened RTUTransport.
func NewRTUClient(transport *RTUTransport, unitID byte, timeout time.Duration) *RTUClient {
	return &RTUClient{transport: transport, unitID: unitID, timeout: timeout}
}

// OpenRTU opens a dedicated serial port and returns a client that owns it.
// Kept for single-client use and tests; app.go uses OpenRTUTransport + NewRTUClient for pooling.
func OpenRTU(mode RTUMode, unitID byte, timeout time.Duration) (*RTUClient, error) {
	if timeout <= 0 {
		timeout = time.Second
	}
	t, err := OpenRTUTransport(mode)
	if err != nil {
		return nil, err
	}
	return NewRTUClient(t, unitID, timeout), nil
}

// Close closes the underlying transport. Only meaningful when the client exclusively owns the transport.
func (c *RTUClient) Close() error {
	return c.transport.Close()
}

func (c *RTUClient) ReadHoldingRegisters(startAddress uint16, quantity uint16) (ReadResult, error) {
	pdu, err := BuildReadHoldingRegistersPDU(startAddress, quantity)
	if err != nil {
		return ReadResult{}, err
	}
	return c.sendReadRequest(pdu, ParseReadHoldingRegistersPDU)
}

func (c *RTUClient) ReadInputRegisters(startAddress uint16, quantity uint16) (ReadResult, error) {
	pdu, err := BuildReadInputRegistersPDU(startAddress, quantity)
	if err != nil {
		return ReadResult{}, err
	}
	return c.sendReadRequest(pdu, ParseReadInputRegistersPDU)
}

func (c *RTUClient) ReadCoils(startAddress uint16, quantity uint16) (ReadBitsResult, error) {
	pdu, err := BuildReadCoilsPDU(startAddress, quantity)
	if err != nil {
		return ReadBitsResult{}, err
	}
	return c.sendBitsRequest(pdu, quantity, ParseReadCoilsPDU)
}

func (c *RTUClient) ReadDiscreteInputs(startAddress uint16, quantity uint16) (ReadBitsResult, error) {
	pdu, err := BuildReadDiscreteInputsPDU(startAddress, quantity)
	if err != nil {
		return ReadBitsResult{}, err
	}
	return c.sendBitsRequest(pdu, quantity, ParseReadDiscreteInputsPDU)
}

func (c *RTUClient) WriteSingleCoil(address uint16, value bool) (WriteResult, error) {
	pdu := BuildWriteSingleCoilPDU(address, value)
	return c.sendWriteRequest(pdu, func(body []byte) error {
		return ParseWriteSingleCoilPDU(body, address, value)
	})
}

func (c *RTUClient) WriteSingleRegister(address uint16, value uint16) (WriteResult, error) {
	pdu := BuildWriteSingleRegisterPDU(address, value)
	return c.sendWriteRequest(pdu, func(body []byte) error {
		return ParseWriteSingleRegisterPDU(body, address, value)
	})
}

func (c *RTUClient) WriteMultipleCoils(startAddress uint16, values []bool) (WriteResult, error) {
	pdu, err := BuildWriteMultipleCoilsPDU(startAddress, values)
	if err != nil {
		return WriteResult{}, err
	}
	return c.sendWriteRequest(pdu, func(body []byte) error {
		return ParseWriteMultipleCoilsPDU(body, startAddress, uint16(len(values)))
	})
}

func (c *RTUClient) WriteMultipleRegisters(startAddress uint16, values []uint16) (WriteResult, error) {
	pdu, err := BuildWriteMultipleRegistersPDU(startAddress, values)
	if err != nil {
		return WriteResult{}, err
	}
	return c.sendWriteRequest(pdu, func(body []byte) error {
		return ParseWriteMultipleRegistersPDU(body, startAddress, uint16(len(values)))
	})
}

func (c *RTUClient) sendReadRequest(pdu []byte, parse func([]byte) ([]uint16, error)) (ReadResult, error) {
	trace, rtt, body, err := c.transport.roundTrip(pdu, c.unitID, c.timeout)
	if err != nil {
		return ReadResult{Trace: trace, RTT: rtt}, err
	}
	values, err := parse(body)
	return ReadResult{Values: values, Trace: trace, RTT: rtt}, err
}

func (c *RTUClient) sendBitsRequest(pdu []byte, quantity uint16, parse func([]byte, uint16) ([]bool, error)) (ReadBitsResult, error) {
	trace, rtt, body, err := c.transport.roundTrip(pdu, c.unitID, c.timeout)
	if err != nil {
		return ReadBitsResult{Trace: trace, RTT: rtt}, err
	}
	values, err := parse(body, quantity)
	return ReadBitsResult{Values: values, Trace: trace, RTT: rtt}, err
}

func (c *RTUClient) sendWriteRequest(pdu []byte, parse func([]byte) error) (WriteResult, error) {
	trace, rtt, body, err := c.transport.roundTrip(pdu, c.unitID, c.timeout)
	if err != nil {
		return WriteResult{Trace: trace, RTT: rtt}, err
	}
	err = parse(body)
	return WriteResult{Trace: trace, RTT: rtt}, err
}

func parseParity(p string) serial.Parity {
	switch p {
	case "E":
		return serial.EvenParity
	case "O":
		return serial.OddParity
	default:
		return serial.NoParity
	}
}

func parseStopBits(bits int) serial.StopBits {
	if bits == 2 {
		return serial.TwoStopBits
	}
	return serial.OneStopBit
}

// GetSerialPorts returns available serial port names.
func GetSerialPorts() ([]string, error) {
	return serial.GetPortsList()
}
