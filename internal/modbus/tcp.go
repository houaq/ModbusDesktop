package modbus

import (
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"sync"
	"time"
)

type TCPClient struct {
	reqMu     sync.Mutex
	mu        sync.Mutex
	conn      net.Conn
	unitID    byte
	timeout   time.Duration
	nextTxnID uint16
}

type Trace struct {
	TX []byte
	RX []byte
}

type ReadResult struct {
	Values []uint16
	Trace  Trace
	RTT    time.Duration
}

type ReadBitsResult struct {
	Values []bool
	Trace  Trace
	RTT    time.Duration
}

type WriteResult struct {
	Trace Trace
	RTT   time.Duration
}

func DialTCP(address string, unitID byte, timeout time.Duration) (*TCPClient, error) {
	if timeout <= 0 {
		timeout = time.Second
	}

	conn, err := net.DialTimeout("tcp", address, timeout)
	if err != nil {
		return nil, err
	}

	return &TCPClient{
		conn:      conn,
		unitID:    unitID,
		timeout:   timeout,
		nextTxnID: 1,
	}, nil
}

func (c *TCPClient) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.conn == nil {
		return nil
	}
	err := c.conn.Close()
	c.conn = nil
	return err
}

func (c *TCPClient) ReadHoldingRegisters(startAddress uint16, quantity uint16) (ReadResult, error) {
	pdu, err := BuildReadHoldingRegistersPDU(startAddress, quantity)
	if err != nil {
		return ReadResult{}, err
	}
	return c.sendReadRequest(pdu, ParseReadHoldingRegistersPDU)
}

func (c *TCPClient) ReadCoils(startAddress uint16, quantity uint16) (ReadBitsResult, error) {
	pdu, err := BuildReadCoilsPDU(startAddress, quantity)
	if err != nil {
		return ReadBitsResult{}, err
	}
	return c.sendBitsRequest(pdu, quantity, ParseReadCoilsPDU)
}

func (c *TCPClient) ReadDiscreteInputs(startAddress uint16, quantity uint16) (ReadBitsResult, error) {
	pdu, err := BuildReadDiscreteInputsPDU(startAddress, quantity)
	if err != nil {
		return ReadBitsResult{}, err
	}
	return c.sendBitsRequest(pdu, quantity, ParseReadDiscreteInputsPDU)
}

func (c *TCPClient) ReadInputRegisters(startAddress uint16, quantity uint16) (ReadResult, error) {
	pdu, err := BuildReadInputRegistersPDU(startAddress, quantity)
	if err != nil {
		return ReadResult{}, err
	}
	return c.sendReadRequest(pdu, ParseReadInputRegistersPDU)
}

func (c *TCPClient) WriteSingleCoil(address uint16, value bool) (WriteResult, error) {
	pdu := BuildWriteSingleCoilPDU(address, value)
	return c.sendWriteRequest(pdu, func(body []byte) error {
		return ParseWriteSingleCoilPDU(body, address, value)
	})
}

func (c *TCPClient) WriteSingleRegister(address uint16, value uint16) (WriteResult, error) {
	pdu := BuildWriteSingleRegisterPDU(address, value)
	return c.sendWriteRequest(pdu, func(body []byte) error {
		return ParseWriteSingleRegisterPDU(body, address, value)
	})
}

func (c *TCPClient) WriteMultipleCoils(startAddress uint16, values []bool) (WriteResult, error) {
	pdu, err := BuildWriteMultipleCoilsPDU(startAddress, values)
	if err != nil {
		return WriteResult{}, err
	}
	return c.sendWriteRequest(pdu, func(body []byte) error {
		return ParseWriteMultipleCoilsPDU(body, startAddress, uint16(len(values)))
	})
}

func (c *TCPClient) WriteMultipleRegisters(startAddress uint16, values []uint16) (WriteResult, error) {
	pdu, err := BuildWriteMultipleRegistersPDU(startAddress, values)
	if err != nil {
		return WriteResult{}, err
	}
	return c.sendWriteRequest(pdu, func(body []byte) error {
		return ParseWriteMultipleRegistersPDU(body, startAddress, uint16(len(values)))
	})
}

func (c *TCPClient) sendReadRequest(pdu []byte, parse func([]byte) ([]uint16, error)) (ReadResult, error) {
	trace, rtt, body, err := c.roundTrip(pdu)
	if err != nil {
		return ReadResult{Trace: trace, RTT: rtt}, err
	}
	values, err := parse(body)
	return ReadResult{
		Values: values,
		Trace:  trace,
		RTT:    rtt,
	}, err
}

func (c *TCPClient) sendBitsRequest(pdu []byte, quantity uint16, parse func([]byte, uint16) ([]bool, error)) (ReadBitsResult, error) {
	trace, rtt, body, err := c.roundTrip(pdu)
	if err != nil {
		return ReadBitsResult{Trace: trace, RTT: rtt}, err
	}
	values, err := parse(body, quantity)
	return ReadBitsResult{
		Values: values,
		Trace:  trace,
		RTT:    rtt,
	}, err
}

func (c *TCPClient) sendWriteRequest(pdu []byte, parse func([]byte) error) (WriteResult, error) {
	trace, rtt, body, err := c.roundTrip(pdu)
	if err != nil {
		return WriteResult{Trace: trace, RTT: rtt}, err
	}
	err = parse(body)
	return WriteResult{
		Trace: trace,
		RTT:   rtt,
	}, err
}

func (c *TCPClient) roundTrip(pdu []byte) (Trace, time.Duration, []byte, error) {
	c.reqMu.Lock()
	defer c.reqMu.Unlock()

	c.mu.Lock()
	if c.conn == nil {
		c.mu.Unlock()
		return Trace{}, 0, nil, fmt.Errorf("not connected")
	}
	conn := c.conn

	transactionID := c.nextTxnID
	c.nextTxnID++
	c.mu.Unlock()

	frame := make([]byte, 7+len(pdu))
	binary.BigEndian.PutUint16(frame[0:2], transactionID)
	binary.BigEndian.PutUint16(frame[2:4], 0)
	binary.BigEndian.PutUint16(frame[4:6], uint16(len(pdu)+1))
	frame[6] = c.unitID
	copy(frame[7:], pdu)

	started := time.Now()
	if err := conn.SetDeadline(started.Add(c.timeout)); err != nil {
		return Trace{TX: frame}, 0, nil, err
	}
	if _, err := conn.Write(frame); err != nil {
		return Trace{TX: frame}, 0, nil, err
	}

	header := make([]byte, 7)
	n, err := io.ReadFull(conn, header)
	if err != nil {
		return Trace{TX: frame, RX: append([]byte{}, header[:n]...)}, time.Since(started), nil, err
	}

	protocolID := binary.BigEndian.Uint16(header[2:4])
	if protocolID != 0 {
		return Trace{TX: frame, RX: header}, time.Since(started), nil, fmt.Errorf("unexpected protocol id %d", protocolID)
	}
	if got := binary.BigEndian.Uint16(header[0:2]); got != transactionID {
		return Trace{TX: frame, RX: header}, time.Since(started), nil, fmt.Errorf("unexpected transaction id %d", got)
	}
	if header[6] != c.unitID {
		return Trace{TX: frame, RX: header}, time.Since(started), nil, fmt.Errorf("unexpected unit id %d", header[6])
	}

	length := int(binary.BigEndian.Uint16(header[4:6]))
	if length < 2 {
		return Trace{TX: frame, RX: header}, time.Since(started), nil, fmt.Errorf("invalid mbap length %d", length)
	}

	body := make([]byte, length-1)
	n, err = io.ReadFull(conn, body)
	if err != nil {
		rx := append(append([]byte{}, header...), body[:n]...)
		return Trace{TX: frame, RX: rx}, time.Since(started), nil, err
	}

	rx := append(append([]byte{}, header...), body...)
	return Trace{TX: frame, RX: rx}, time.Since(started), body, nil
}
