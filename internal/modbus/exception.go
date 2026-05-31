package modbus

import "fmt"

type ExceptionError struct {
	Code byte
}

func (e ExceptionError) Error() string {
	if ExceptionName(e.Code) == "Unknown" {
		return fmt.Sprintf("Exception 0x%02X Unknown", e.Code)
	}
	return fmt.Sprintf("Exception %02X %s", e.Code, ExceptionName(e.Code))
}

func ExceptionName(code byte) string {
	switch code {
	case 0x01:
		return "Illegal Function"
	case 0x02:
		return "Illegal Data Address"
	case 0x03:
		return "Illegal Data Value"
	case 0x04:
		return "Server Device Failure"
	case 0x05:
		return "Acknowledge"
	case 0x06:
		return "Server Device Busy"
	case 0x08:
		return "Memory Parity Error"
	case 0x0A:
		return "Gateway Path Unavailable"
	case 0x0B:
		return "Gateway Target Device Failed to Respond"
	default:
		return "Unknown"
	}
}
