package main

import (
	"encoding/binary"
	"io"
	"net"
	"testing"
	"time"
)

const testTaskID = "test"

func TestReadHoldingRegistersMarksTransportError(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		_ = conn.Close()
	}()
	defer func() {
		_ = listener.Close()
		<-done
	}()

	app := NewApp()
	connected := app.ConnectTCP(testTaskID, TCPConnectRequest{
		Host:      listener.Addr().(*net.TCPAddr).IP.String(),
		Port:      listener.Addr().(*net.TCPAddr).Port,
		UnitID:    1,
		TimeoutMS: int((100 * time.Millisecond).Milliseconds()),
	})
	if !connected.OK {
		t.Fatalf("connect failed: %s", connected.Message)
	}

	response := app.ReadHoldingRegisters(testTaskID, ReadHoldingRequest{StartAddress: 0, Quantity: 1})
	if response.OK {
		t.Fatal("expected read failure")
	}
	if response.State.ConnectionState != "Error" {
		t.Fatalf("connection state = %q, want Error", response.State.ConnectionState)
	}
}

func TestReadHoldingRegistersKeepsConnectionOnTimeout(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		buf := make([]byte, 12)
		_, _ = conn.Read(buf)
		time.Sleep(50 * time.Millisecond)
	}()
	defer func() {
		_ = listener.Close()
		<-done
	}()

	app := NewApp()
	connected := app.ConnectTCP(testTaskID, TCPConnectRequest{
		Host:      listener.Addr().(*net.TCPAddr).IP.String(),
		Port:      listener.Addr().(*net.TCPAddr).Port,
		UnitID:    1,
		TimeoutMS: int((10 * time.Millisecond).Milliseconds()),
	})
	if !connected.OK {
		t.Fatalf("connect failed: %s", connected.Message)
	}

	response := app.ReadHoldingRegisters(testTaskID, ReadHoldingRequest{StartAddress: 0, Quantity: 1})
	if response.OK {
		t.Fatal("expected read timeout")
	}
	if response.State.ConnectionState != "Connected" {
		t.Fatalf("connection state = %q, want Connected", response.State.ConnectionState)
	}
	if response.State.TimeoutCount != 1 {
		t.Fatalf("timeout count = %d, want 1", response.State.TimeoutCount)
	}
	if response.State.ErrorCount != 0 {
		t.Fatalf("error count = %d, want 0", response.State.ErrorCount)
	}
}

func TestWriteSingleRegisterAcceptsHexValue(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		header := make([]byte, 7)
		if _, err := io.ReadFull(conn, header); err != nil {
			return
		}
		body := make([]byte, int(binary.BigEndian.Uint16(header[4:6]))-1)
		if _, err := io.ReadFull(conn, body); err != nil {
			return
		}
		frame := append(header, body...)
		if got := frame[7]; got != 0x06 {
			t.Errorf("function = 0x%02X, want 0x06", got)
		}
		if value := binary.BigEndian.Uint16(frame[10:12]); value != 0x1234 {
			t.Errorf("value = 0x%04X, want 0x1234", value)
		}
		_, _ = conn.Write(frame)
	}()
	defer func() {
		_ = listener.Close()
		<-done
	}()

	app := NewApp()
	connected := app.ConnectTCP(testTaskID, TCPConnectRequest{
		Host:      listener.Addr().(*net.TCPAddr).IP.String(),
		Port:      listener.Addr().(*net.TCPAddr).Port,
		UnitID:    1,
		TimeoutMS: int((100 * time.Millisecond).Milliseconds()),
	})
	if !connected.OK {
		t.Fatalf("connect failed: %s", connected.Message)
	}

	response := app.WriteSingleRegister(testTaskID, WriteSingleRegisterRequest{Address: 2, Value: "0x1234"})
	if !response.OK {
		t.Fatalf("write failed: %s", response.Error)
	}
}

func TestWriteSingleRegisterMismatchedEchoKeepsConnected(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		header := make([]byte, 7)
		if _, err := io.ReadFull(conn, header); err != nil {
			return
		}
		body := make([]byte, int(binary.BigEndian.Uint16(header[4:6]))-1)
		if _, err := io.ReadFull(conn, body); err != nil {
			return
		}
		frame := append(header, body...)
		binary.BigEndian.PutUint16(frame[10:12], 0x9999)
		_, _ = conn.Write(frame)
	}()
	defer func() {
		_ = listener.Close()
		<-done
	}()

	app := NewApp()
	connected := app.ConnectTCP(testTaskID, TCPConnectRequest{
		Host:      listener.Addr().(*net.TCPAddr).IP.String(),
		Port:      listener.Addr().(*net.TCPAddr).Port,
		UnitID:    1,
		TimeoutMS: int((100 * time.Millisecond).Milliseconds()),
	})
	if !connected.OK {
		t.Fatalf("connect failed: %s", connected.Message)
	}

	response := app.WriteSingleRegister(testTaskID, WriteSingleRegisterRequest{Address: 2, Value: "0x1234"})
	if response.OK {
		t.Fatal("expected write failure")
	}
	if response.State.ConnectionState != "Connected" {
		t.Fatalf("connection state = %q, want Connected", response.State.ConnectionState)
	}
	if response.State.ErrorCount != 1 {
		t.Fatalf("error count = %d, want 1", response.State.ErrorCount)
	}
}

func TestWriteMultipleCoilsSendsFC15(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		header := make([]byte, 7)
		if _, err := io.ReadFull(conn, header); err != nil {
			return
		}
		body := make([]byte, int(binary.BigEndian.Uint16(header[4:6]))-1)
		if _, err := io.ReadFull(conn, body); err != nil {
			return
		}
		frame := append(header, body...)
		if got := frame[7]; got != 0x0F {
			t.Errorf("function = 0x%02X, want 0x0F", got)
		}
		if packed := frame[13]; packed != 0b00000101 {
			t.Errorf("packed coils = 0b%08b, want 0b00000101", packed)
		}

		response := make([]byte, 12)
		copy(response[:7], frame[:7])
		binary.BigEndian.PutUint16(response[4:6], 6)
		response[7] = 0x0F
		copy(response[8:12], frame[8:12])
		_, _ = conn.Write(response)
	}()
	defer func() {
		_ = listener.Close()
		<-done
	}()

	app := NewApp()
	connected := app.ConnectTCP(testTaskID, TCPConnectRequest{
		Host:      listener.Addr().(*net.TCPAddr).IP.String(),
		Port:      listener.Addr().(*net.TCPAddr).Port,
		UnitID:    1,
		TimeoutMS: int((100 * time.Millisecond).Milliseconds()),
	})
	if !connected.OK {
		t.Fatalf("connect failed: %s", connected.Message)
	}

	response := app.WriteMultipleCoils(testTaskID, WriteMultipleCoilsRequest{
		StartAddress: 10,
		Values:       []bool{true, false, true},
	})
	if !response.OK {
		t.Fatalf("write failed: %s", response.Error)
	}
}

func TestWriteMultipleRegistersSendsFC16(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		header := make([]byte, 7)
		if _, err := io.ReadFull(conn, header); err != nil {
			return
		}
		body := make([]byte, int(binary.BigEndian.Uint16(header[4:6]))-1)
		if _, err := io.ReadFull(conn, body); err != nil {
			return
		}
		frame := append(header, body...)
		if got := frame[7]; got != 0x10 {
			t.Errorf("function = 0x%02X, want 0x10", got)
		}
		if first := binary.BigEndian.Uint16(frame[13:15]); first != 0x1234 {
			t.Errorf("first value = 0x%04X, want 0x1234", first)
		}
		if second := binary.BigEndian.Uint16(frame[15:17]); second != 0xABCD {
			t.Errorf("second value = 0x%04X, want 0xABCD", second)
		}

		response := make([]byte, 12)
		copy(response[:7], frame[:7])
		binary.BigEndian.PutUint16(response[4:6], 6)
		response[7] = 0x10
		copy(response[8:12], frame[8:12])
		_, _ = conn.Write(response)
	}()
	defer func() {
		_ = listener.Close()
		<-done
	}()

	app := NewApp()
	connected := app.ConnectTCP(testTaskID, TCPConnectRequest{
		Host:      listener.Addr().(*net.TCPAddr).IP.String(),
		Port:      listener.Addr().(*net.TCPAddr).Port,
		UnitID:    1,
		TimeoutMS: int((100 * time.Millisecond).Milliseconds()),
	})
	if !connected.OK {
		t.Fatalf("connect failed: %s", connected.Message)
	}

	response := app.WriteMultipleRegisters(testTaskID, WriteMultipleRegistersRequest{
		StartAddress: 6,
		Values:       []int{0x1234, 0xABCD},
	})
	if !response.OK {
		t.Fatalf("write failed: %s", response.Error)
	}
}
