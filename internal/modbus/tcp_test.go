package modbus

import (
	"encoding/binary"
	"errors"
	"io"
	"net"
	"testing"
	"time"
)

func TestReadHoldingRegisters(t *testing.T) {
	addr, stop := startMockTCPServer(t, func(frame []byte) []byte {
		if got := frame[7]; got != FunctionReadHoldingRegisters {
			t.Fatalf("function = 0x%02X", got)
		}
		response := make([]byte, 13)
		copy(response[:7], frame[:7])
		binary.BigEndian.PutUint16(response[4:6], 7)
		response[7] = FunctionReadHoldingRegisters
		response[8] = 4
		binary.BigEndian.PutUint16(response[9:11], 0x1234)
		binary.BigEndian.PutUint16(response[11:13], 0xABCD)
		return response
	})
	defer stop()

	client, err := DialTCP(addr, 1, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	result, err := client.ReadHoldingRegisters(0, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Values) != 2 || result.Values[0] != 0x1234 || result.Values[1] != 0xABCD {
		t.Fatalf("values = %#v", result.Values)
	}
	if len(result.Trace.TX) == 0 || len(result.Trace.RX) == 0 {
		t.Fatalf("expected raw TX/RX traces")
	}
}

func TestReadInputRegisters(t *testing.T) {
	addr, stop := startMockTCPServer(t, func(frame []byte) []byte {
		if got := frame[7]; got != FunctionReadInputRegisters {
			t.Fatalf("function = 0x%02X", got)
		}
		response := make([]byte, 11)
		copy(response[:7], frame[:7])
		binary.BigEndian.PutUint16(response[4:6], 5)
		response[7] = FunctionReadInputRegisters
		response[8] = 2
		binary.BigEndian.PutUint16(response[9:11], 0x4567)
		return response
	})
	defer stop()

	client, err := DialTCP(addr, 1, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	result, err := client.ReadInputRegisters(0, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Values) != 1 || result.Values[0] != 0x4567 {
		t.Fatalf("values = %#v", result.Values)
	}
}

func TestReadCoils(t *testing.T) {
	addr, stop := startMockTCPServer(t, func(frame []byte) []byte {
		if got := frame[7]; got != FunctionReadCoils {
			t.Fatalf("function = 0x%02X", got)
		}
		response := make([]byte, 10)
		copy(response[:7], frame[:7])
		binary.BigEndian.PutUint16(response[4:6], 4)
		response[7] = FunctionReadCoils
		response[8] = 1
		response[9] = 0b00000101
		return response
	})
	defer stop()

	client, err := DialTCP(addr, 1, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	result, err := client.ReadCoils(0, 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Values) != 3 || !result.Values[0] || result.Values[1] || !result.Values[2] {
		t.Fatalf("values = %#v", result.Values)
	}
}

func TestReadDiscreteInputs(t *testing.T) {
	addr, stop := startMockTCPServer(t, func(frame []byte) []byte {
		if got := frame[7]; got != FunctionReadDiscreteInputs {
			t.Fatalf("function = 0x%02X", got)
		}
		response := make([]byte, 10)
		copy(response[:7], frame[:7])
		binary.BigEndian.PutUint16(response[4:6], 4)
		response[7] = FunctionReadDiscreteInputs
		response[8] = 1
		response[9] = 0b00000010
		return response
	})
	defer stop()

	client, err := DialTCP(addr, 1, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	result, err := client.ReadDiscreteInputs(0, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Values) != 2 || result.Values[0] || !result.Values[1] {
		t.Fatalf("values = %#v", result.Values)
	}
}

func TestWriteSingleCoil(t *testing.T) {
	addr, stop := startMockTCPServer(t, func(frame []byte) []byte {
		if got := frame[7]; got != FunctionWriteSingleCoil {
			t.Fatalf("function = 0x%02X", got)
		}
		if value := binary.BigEndian.Uint16(frame[10:12]); value != 0xFF00 {
			t.Fatalf("value = 0x%04X", value)
		}
		response := make([]byte, 12)
		copy(response, frame)
		return response
	})
	defer stop()

	client, err := DialTCP(addr, 1, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	result, err := client.WriteSingleCoil(3, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Trace.TX) == 0 || len(result.Trace.RX) == 0 {
		t.Fatalf("expected raw TX/RX traces")
	}
}

func TestBuildWriteSingleCoilPDUValues(t *testing.T) {
	on := BuildWriteSingleCoilPDU(3, true)
	if value := binary.BigEndian.Uint16(on[3:5]); value != 0xFF00 {
		t.Fatalf("on value = 0x%04X, want 0xFF00", value)
	}

	off := BuildWriteSingleCoilPDU(3, false)
	if value := binary.BigEndian.Uint16(off[3:5]); value != 0x0000 {
		t.Fatalf("off value = 0x%04X, want 0x0000", value)
	}
}

func TestWriteMultipleCoils(t *testing.T) {
	addr, stop := startMockTCPServer(t, func(frame []byte) []byte {
		if got := frame[7]; got != FunctionWriteMultipleCoils {
			t.Fatalf("function = 0x%02X", got)
		}
		if address := binary.BigEndian.Uint16(frame[8:10]); address != 10 {
			t.Fatalf("address = %d", address)
		}
		if quantity := binary.BigEndian.Uint16(frame[10:12]); quantity != 3 {
			t.Fatalf("quantity = %d", quantity)
		}
		if byteCount := frame[12]; byteCount != 1 {
			t.Fatalf("byte count = %d", byteCount)
		}
		if packed := frame[13]; packed != 0b00000101 {
			t.Fatalf("packed coils = 0b%08b", packed)
		}

		response := make([]byte, 12)
		copy(response[:7], frame[:7])
		binary.BigEndian.PutUint16(response[4:6], 6)
		response[7] = FunctionWriteMultipleCoils
		binary.BigEndian.PutUint16(response[8:10], 10)
		binary.BigEndian.PutUint16(response[10:12], 3)
		return response
	})
	defer stop()

	client, err := DialTCP(addr, 1, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	result, err := client.WriteMultipleCoils(10, []bool{true, false, true})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Trace.TX) == 0 || len(result.Trace.RX) == 0 {
		t.Fatalf("expected raw TX/RX traces")
	}
}

func TestWriteMultipleCoilsMismatchedQuantity(t *testing.T) {
	addr, stop := startMockTCPServer(t, func(frame []byte) []byte {
		response := make([]byte, 12)
		copy(response[:7], frame[:7])
		binary.BigEndian.PutUint16(response[4:6], 6)
		response[7] = FunctionWriteMultipleCoils
		binary.BigEndian.PutUint16(response[8:10], 10)
		binary.BigEndian.PutUint16(response[10:12], 2)
		return response
	})
	defer stop()

	client, err := DialTCP(addr, 1, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	if _, err := client.WriteMultipleCoils(10, []bool{true, false, true}); err == nil {
		t.Fatal("expected mismatched quantity error")
	}
}

func TestWriteSingleRegister(t *testing.T) {
	addr, stop := startMockTCPServer(t, func(frame []byte) []byte {
		if got := frame[7]; got != FunctionWriteSingleRegister {
			t.Fatalf("function = 0x%02X", got)
		}
		if value := binary.BigEndian.Uint16(frame[10:12]); value != 0x1234 {
			t.Fatalf("value = 0x%04X", value)
		}
		response := make([]byte, 12)
		copy(response, frame)
		return response
	})
	defer stop()

	client, err := DialTCP(addr, 1, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	result, err := client.WriteSingleRegister(4, 0x1234)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Trace.TX) == 0 || len(result.Trace.RX) == 0 {
		t.Fatalf("expected raw TX/RX traces")
	}
}

func TestParseWriteSingleRegisterPDU(t *testing.T) {
	ok := []byte{FunctionWriteSingleRegister, 0x00, 0x04, 0x12, 0x34}
	if err := ParseWriteSingleRegisterPDU(ok, 4, 0x1234); err != nil {
		t.Fatal(err)
	}

	wrongValue := []byte{FunctionWriteSingleRegister, 0x00, 0x04, 0x99, 0x99}
	if err := ParseWriteSingleRegisterPDU(wrongValue, 4, 0x1234); err == nil {
		t.Fatal("expected mismatched value error")
	}

	exception := []byte{FunctionWriteSingleRegister | 0x80, 0x03}
	var exceptionErr ExceptionError
	if err := ParseWriteSingleRegisterPDU(exception, 4, 0x1234); !errors.As(err, &exceptionErr) || exceptionErr.Code != 0x03 {
		t.Fatalf("err = %v", err)
	}
}

func TestWriteMultipleRegisters(t *testing.T) {
	addr, stop := startMockTCPServer(t, func(frame []byte) []byte {
		if got := frame[7]; got != FunctionWriteMultipleRegisters {
			t.Fatalf("function = 0x%02X", got)
		}
		if address := binary.BigEndian.Uint16(frame[8:10]); address != 6 {
			t.Fatalf("address = %d", address)
		}
		if quantity := binary.BigEndian.Uint16(frame[10:12]); quantity != 2 {
			t.Fatalf("quantity = %d", quantity)
		}
		if byteCount := frame[12]; byteCount != 4 {
			t.Fatalf("byte count = %d", byteCount)
		}
		if first := binary.BigEndian.Uint16(frame[13:15]); first != 0x1234 {
			t.Fatalf("first value = 0x%04X", first)
		}
		if second := binary.BigEndian.Uint16(frame[15:17]); second != 0xABCD {
			t.Fatalf("second value = 0x%04X", second)
		}

		response := make([]byte, 12)
		copy(response[:7], frame[:7])
		binary.BigEndian.PutUint16(response[4:6], 6)
		response[7] = FunctionWriteMultipleRegisters
		binary.BigEndian.PutUint16(response[8:10], 6)
		binary.BigEndian.PutUint16(response[10:12], 2)
		return response
	})
	defer stop()

	client, err := DialTCP(addr, 1, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	result, err := client.WriteMultipleRegisters(6, []uint16{0x1234, 0xABCD})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Trace.TX) == 0 || len(result.Trace.RX) == 0 {
		t.Fatalf("expected raw TX/RX traces")
	}
}

func TestWriteMultipleRegistersMismatchedQuantity(t *testing.T) {
	addr, stop := startMockTCPServer(t, func(frame []byte) []byte {
		response := make([]byte, 12)
		copy(response[:7], frame[:7])
		binary.BigEndian.PutUint16(response[4:6], 6)
		response[7] = FunctionWriteMultipleRegisters
		binary.BigEndian.PutUint16(response[8:10], 6)
		binary.BigEndian.PutUint16(response[10:12], 1)
		return response
	})
	defer stop()

	client, err := DialTCP(addr, 1, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	if _, err := client.WriteMultipleRegisters(6, []uint16{0x1234, 0xABCD}); err == nil {
		t.Fatal("expected mismatched quantity error")
	}
}

func TestWriteSingleRegisterMismatchedEcho(t *testing.T) {
	addr, stop := startMockTCPServer(t, func(frame []byte) []byte {
		response := make([]byte, 12)
		copy(response, frame)
		binary.BigEndian.PutUint16(response[10:12], 0x9999)
		return response
	})
	defer stop()

	client, err := DialTCP(addr, 1, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	if _, err := client.WriteSingleRegister(4, 0x1234); err == nil {
		t.Fatal("expected mismatched echo error")
	}
}

func TestReadHoldingRegistersException(t *testing.T) {
	addr, stop := startMockTCPServer(t, func(frame []byte) []byte {
		response := make([]byte, 9)
		copy(response[:7], frame[:7])
		binary.BigEndian.PutUint16(response[4:6], 3)
		response[7] = FunctionReadHoldingRegisters | 0x80
		response[8] = 0x02
		return response
	})
	defer stop()

	client, err := DialTCP(addr, 1, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	_, err = client.ReadHoldingRegisters(0, 1)
	var exception ExceptionError
	if !errors.As(err, &exception) || exception.Code != 0x02 {
		t.Fatalf("err = %v", err)
	}
}

func TestUnknownExceptionErrorFormat(t *testing.T) {
	err := ExceptionError{Code: 0xEF}
	if got := err.Error(); got != "Exception 0xEF Unknown" {
		t.Fatalf("error = %q", got)
	}
}

func TestReadHoldingRegistersTimeout(t *testing.T) {
	addr, stop := startMockTCPServer(t, func(frame []byte) []byte {
		time.Sleep(50 * time.Millisecond)
		return nil
	})
	defer stop()

	client, err := DialTCP(addr, 1, 10*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	_, err = client.ReadHoldingRegisters(0, 1)
	if err == nil {
		t.Fatal("expected timeout")
	}
}

func TestReadHoldingRegistersPartialHeaderTrace(t *testing.T) {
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
		_, _ = conn.Write([]byte{0x00, 0x01})
	}()
	defer func() {
		_ = listener.Close()
		<-done
	}()

	client, err := DialTCP(listener.Addr().String(), 1, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	result, err := client.ReadHoldingRegisters(0, 1)
	if err == nil {
		t.Fatal("expected short header error")
	}
	if len(result.Trace.RX) != 2 {
		t.Fatalf("rx trace length = %d, want 2", len(result.Trace.RX))
	}
}

func startMockTCPServer(t *testing.T, handler func([]byte) []byte) (string, func()) {
	t.Helper()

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
		length := int(binary.BigEndian.Uint16(header[4:6]))
		body := make([]byte, length-1)
		if _, err := io.ReadFull(conn, body); err != nil {
			return
		}
		frame := append(header, body...)
		if response := handler(frame); response != nil {
			_, _ = conn.Write(response)
		}
	}()

	stop := func() {
		_ = listener.Close()
		<-done
	}
	return listener.Addr().String(), stop
}
