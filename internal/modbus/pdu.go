package modbus

import (
	"encoding/binary"
	"fmt"
)

const (
	FunctionReadCoils              byte = 0x01
	FunctionReadDiscreteInputs     byte = 0x02
	FunctionReadHoldingRegisters   byte = 0x03
	FunctionReadInputRegisters     byte = 0x04
	FunctionWriteSingleCoil        byte = 0x05
	FunctionWriteSingleRegister    byte = 0x06
	FunctionWriteMultipleCoils     byte = 0x0F
	FunctionWriteMultipleRegisters byte = 0x10
)

func BuildReadCoilsPDU(startAddress uint16, quantity uint16) ([]byte, error) {
	return buildReadBitsPDU(FunctionReadCoils, "coil", startAddress, quantity)
}

func BuildReadDiscreteInputsPDU(startAddress uint16, quantity uint16) ([]byte, error) {
	return buildReadBitsPDU(FunctionReadDiscreteInputs, "discrete input", startAddress, quantity)
}

func BuildReadHoldingRegistersPDU(startAddress uint16, quantity uint16) ([]byte, error) {
	return buildReadRegistersPDU(FunctionReadHoldingRegisters, "holding", startAddress, quantity)
}

func BuildReadInputRegistersPDU(startAddress uint16, quantity uint16) ([]byte, error) {
	return buildReadRegistersPDU(FunctionReadInputRegisters, "input", startAddress, quantity)
}

func BuildWriteSingleCoilPDU(address uint16, value bool) []byte {
	var rawValue uint16
	if value {
		rawValue = 0xFF00
	}
	return buildWriteSinglePDU(FunctionWriteSingleCoil, address, rawValue)
}

func BuildWriteSingleRegisterPDU(address uint16, value uint16) []byte {
	return buildWriteSinglePDU(FunctionWriteSingleRegister, address, value)
}

func BuildWriteMultipleCoilsPDU(startAddress uint16, values []bool) ([]byte, error) {
	quantity := len(values)
	if quantity < 1 || quantity > 1968 {
		return nil, fmt.Errorf("coil quantity must be 1-1968")
	}

	byteCount := (quantity + 7) / 8
	pdu := make([]byte, 6+byteCount)
	pdu[0] = FunctionWriteMultipleCoils
	binary.BigEndian.PutUint16(pdu[1:3], startAddress)
	binary.BigEndian.PutUint16(pdu[3:5], uint16(quantity))
	pdu[5] = byte(byteCount)
	for i, value := range values {
		if value {
			pdu[6+i/8] |= 1 << uint(i%8)
		}
	}
	return pdu, nil
}

func BuildWriteMultipleRegistersPDU(startAddress uint16, values []uint16) ([]byte, error) {
	quantity := len(values)
	if quantity < 1 || quantity > 123 {
		return nil, fmt.Errorf("register quantity must be 1-123")
	}

	pdu := make([]byte, 6+quantity*2)
	pdu[0] = FunctionWriteMultipleRegisters
	binary.BigEndian.PutUint16(pdu[1:3], startAddress)
	binary.BigEndian.PutUint16(pdu[3:5], uint16(quantity))
	pdu[5] = byte(quantity * 2)
	for i, value := range values {
		offset := 6 + i*2
		binary.BigEndian.PutUint16(pdu[offset:offset+2], value)
	}
	return pdu, nil
}

func buildWriteSinglePDU(function byte, address uint16, value uint16) []byte {
	pdu := make([]byte, 5)
	pdu[0] = function
	binary.BigEndian.PutUint16(pdu[1:3], address)
	binary.BigEndian.PutUint16(pdu[3:5], value)
	return pdu
}

func buildReadBitsPDU(function byte, label string, startAddress uint16, quantity uint16) ([]byte, error) {
	if quantity < 1 || quantity > 2000 {
		return nil, fmt.Errorf("%s quantity must be 1-2000", label)
	}

	pdu := make([]byte, 5)
	pdu[0] = function
	binary.BigEndian.PutUint16(pdu[1:3], startAddress)
	binary.BigEndian.PutUint16(pdu[3:5], quantity)
	return pdu, nil
}

func buildReadRegistersPDU(function byte, label string, startAddress uint16, quantity uint16) ([]byte, error) {
	if quantity < 1 || quantity > 125 {
		return nil, fmt.Errorf("%s register quantity must be 1-125", label)
	}

	pdu := make([]byte, 5)
	pdu[0] = function
	binary.BigEndian.PutUint16(pdu[1:3], startAddress)
	binary.BigEndian.PutUint16(pdu[3:5], quantity)
	return pdu, nil
}

func ParseReadCoilsPDU(pdu []byte, quantity uint16) ([]bool, error) {
	return parseReadBitsPDU(FunctionReadCoils, pdu, quantity)
}

func ParseReadDiscreteInputsPDU(pdu []byte, quantity uint16) ([]bool, error) {
	return parseReadBitsPDU(FunctionReadDiscreteInputs, pdu, quantity)
}

func ParseReadHoldingRegistersPDU(pdu []byte) ([]uint16, error) {
	return parseReadRegistersPDU(FunctionReadHoldingRegisters, pdu)
}

func ParseReadInputRegistersPDU(pdu []byte) ([]uint16, error) {
	return parseReadRegistersPDU(FunctionReadInputRegisters, pdu)
}

func ParseWriteSingleCoilPDU(pdu []byte, expectedAddress uint16, expectedValue bool) error {
	var rawValue uint16
	if expectedValue {
		rawValue = 0xFF00
	}
	return parseWriteSinglePDU(FunctionWriteSingleCoil, pdu, expectedAddress, rawValue)
}

func ParseWriteSingleRegisterPDU(pdu []byte, expectedAddress uint16, expectedValue uint16) error {
	return parseWriteSinglePDU(FunctionWriteSingleRegister, pdu, expectedAddress, expectedValue)
}

func ParseWriteMultipleCoilsPDU(pdu []byte, expectedAddress uint16, expectedQuantity uint16) error {
	return parseWriteMultipleResponsePDU(FunctionWriteMultipleCoils, pdu, expectedAddress, expectedQuantity)
}

func ParseWriteMultipleRegistersPDU(pdu []byte, expectedAddress uint16, expectedQuantity uint16) error {
	return parseWriteMultipleResponsePDU(FunctionWriteMultipleRegisters, pdu, expectedAddress, expectedQuantity)
}

func parseWriteMultipleResponsePDU(function byte, pdu []byte, expectedAddress uint16, expectedQuantity uint16) error {
	if len(pdu) < 2 {
		return fmt.Errorf("short response pdu")
	}
	if pdu[0] == function|0x80 {
		return ExceptionError{Code: pdu[1]}
	}
	if pdu[0] != function {
		return fmt.Errorf("unexpected function code 0x%02X", pdu[0])
	}
	if len(pdu) != 5 {
		return fmt.Errorf("write response pdu length = %d, want 5", len(pdu))
	}
	address := binary.BigEndian.Uint16(pdu[1:3])
	quantity := binary.BigEndian.Uint16(pdu[3:5])
	if address != expectedAddress {
		return fmt.Errorf("write response address = %d, want %d", address, expectedAddress)
	}
	if quantity != expectedQuantity {
		return fmt.Errorf("write response quantity = %d, want %d", quantity, expectedQuantity)
	}
	return nil
}

func parseReadBitsPDU(function byte, pdu []byte, quantity uint16) ([]bool, error) {
	if len(pdu) < 2 {
		return nil, fmt.Errorf("short response pdu")
	}
	if pdu[0] == function|0x80 {
		return nil, ExceptionError{Code: pdu[1]}
	}
	if pdu[0] != function {
		return nil, fmt.Errorf("unexpected function code 0x%02X", pdu[0])
	}

	byteCount := int(pdu[1])
	if byteCount != len(pdu)-2 {
		return nil, fmt.Errorf("byte count %d does not match payload length %d", byteCount, len(pdu)-2)
	}
	if byteCount < int((quantity+7)/8) {
		return nil, fmt.Errorf("byte count %d too short for quantity %d", byteCount, quantity)
	}

	values := make([]bool, quantity)
	for i := range values {
		values[i] = pdu[2+i/8]&(1<<uint(i%8)) != 0
	}
	return values, nil
}

func parseReadRegistersPDU(function byte, pdu []byte) ([]uint16, error) {
	if len(pdu) < 2 {
		return nil, fmt.Errorf("short response pdu")
	}
	if pdu[0] == function|0x80 {
		if len(pdu) < 2 {
			return nil, fmt.Errorf("short exception response")
		}
		return nil, ExceptionError{Code: pdu[1]}
	}
	if pdu[0] != function {
		return nil, fmt.Errorf("unexpected function code 0x%02X", pdu[0])
	}

	byteCount := int(pdu[1])
	if byteCount != len(pdu)-2 {
		return nil, fmt.Errorf("byte count %d does not match payload length %d", byteCount, len(pdu)-2)
	}
	if byteCount%2 != 0 {
		return nil, fmt.Errorf("register byte count must be even")
	}

	values := make([]uint16, byteCount/2)
	for i := range values {
		offset := 2 + i*2
		values[i] = binary.BigEndian.Uint16(pdu[offset : offset+2])
	}
	return values, nil
}

func parseWriteSinglePDU(function byte, pdu []byte, expectedAddress uint16, expectedValue uint16) error {
	if len(pdu) < 2 {
		return fmt.Errorf("short response pdu")
	}
	if pdu[0] == function|0x80 {
		return ExceptionError{Code: pdu[1]}
	}
	if pdu[0] != function {
		return fmt.Errorf("unexpected function code 0x%02X", pdu[0])
	}
	if len(pdu) != 5 {
		return fmt.Errorf("write response pdu length = %d, want 5", len(pdu))
	}
	address := binary.BigEndian.Uint16(pdu[1:3])
	value := binary.BigEndian.Uint16(pdu[3:5])
	if address != expectedAddress {
		return fmt.Errorf("write response address = %d, want %d", address, expectedAddress)
	}
	if value != expectedValue {
		return fmt.Errorf("write response value = 0x%04X, want 0x%04X", value, expectedValue)
	}
	return nil
}
