package mcprotocol

import (
	"encoding/binary"
	"fmt"
	"strings"
)

/*
/*
Wrrite Result 
1. Word
2. Bit
*/
type WriteResult struct {
	Words []uint16
	Bits  []bool
}

/*
Write เป็น entry point กลาง **เช็คจาก deviceKind ของ device ที่ระบุ**
แล้วเรียก WriteWord หรือ ReadWord ให้เองโดยอัตโนมัติ
*/
func (client *Client3E) Write(device string, start string, values interface{}) error {
	// look up device kind, unknown device treated as error
	kind, ok := deviceKind[device]
	if !ok {
		return fmt.Errorf("mcprotocol: unknown device %q: no kind defined", device)
	}

	switch kind {
	case KindWord:
		vals, ok := values.([]int16)
		if !ok {
			return fmt.Errorf("mcprotocol: device %q is a word device, expected []uint16, got %T", device, values)
		}
		return client.writeWords(device, start, vals)

	case KindBit:
		bits, ok := values.([]bool)
		if !ok {
			return fmt.Errorf("mcprotocol: device %q is a bit device, expected []bool, got %T", device, values)
		}
		return client.writeBits(device, start, bits)

	default:
		return fmt.Errorf("mcprotocol: unsupported device kind for %q", device)
	}
}

// WriteWords writes a slice of uint16 values to the PLC starting at the given device/address.
func (client *Client3E) writeWords(device string, start string, values []int16) error {
	// resolve address string to int
	address, err := resolveAddress(device, start)
	if err != nil {
		return err
	}

	// validate request device address
	device, err = client.validate(device, address, len(values))
	if err != nil {
		return err
	}

	switch client.mode {
	case ModeBinary:
		// address/count portion of the body
		body, err := client.binaryBody(device, address, len(values))
		if err != nil {
			return err
		}

		// encode each value as 2-byte little-endian and append after address/count
		wbuf := make([]byte, len(values)*2)
		for i, v := range values {
			binary.LittleEndian.PutUint16(wbuf[i*2:], uint16(v))
		}
		body = append(body, wbuf...)

		// build binary frame and send it, get raw response
		resp, err := client.sendBinary(buildBinary(client.timer, cmdWrite, subcWord, body))
		if err != nil {
			return err
		}

		// validate response end code only, write has no payload to parse
		_, err = checkBinary(resp)
		return err

	case ModeASCII:
		// address/count portion of the body
		body, err := client.asciiBody(device, address, len(values))
		if err != nil {
			return err
		}

		// encode each value as 4-char hex and append after address/count
		var sb strings.Builder
		sb.Grow(len(body) + len(values)*4)
		sb.WriteString(body)
		for _, v := range values {
			sb.WriteString(fmt.Sprintf("%04X", uint16(v)))
		}

		// build ASCII frame string and send it, get raw string response
		resp, err := client.sendASCII(buildASCII(client.timer, cmdWrite, subcWord, sb.String()))
		if err != nil {
			return err
		}

		// validate response end code only, write has no payload to parse
		_, err = checkASCII(resp)
		return err

	default:
		return connErr("unsupported mode")
	}
}

// WriteBits writes a slice of bool values to the PLC starting at the given device/address.
func (client *Client3E) writeBits(device string, start string, values []bool) error {
	// resolve address string to int
	address, err := resolveAddress(device, start)
	if err != nil {
		return err
	}

	// validate request device address
	device, err = client.validate(device, address, len(values))
	if err != nil {
		return err
	}

	switch client.mode {
	case ModeBinary:
		// address/count portion of the body
		body, err := client.binaryBody(device, address, len(values))
		if err != nil {
			return err
		}

		// pack 2 bits per byte: even index = upper nibble bit0, odd index = lower nibble bit0
		buf := make([]byte, (len(values)+1)/2)
		for i, v := range values {
			if v {
				if i%2 == 0 {
					buf[i/2] |= 0x10
				} else {
					buf[i/2] |= 0x01
				}
			}
		}
		body = append(body, buf...)

		// build binary frame and send it, get raw response
		resp, err := client.sendBinary(buildBinary(client.timer, cmdWrite, subcBit, body))
		if err != nil {
			return err
		}

		// validate response end code only, write has no payload to parse
		_, err = checkBinary(resp)
		return err

	case ModeASCII:
		// address/count portion of the body
		body, err := client.asciiBody(device, address, len(values))
		if err != nil {
			return err
		}

		// encode each bit as '1' or '0' char and append after address/count
		var sb strings.Builder
		sb.Grow(len(body) + len(values))
		sb.WriteString(body)
		for _, v := range values {
			if v {
				sb.WriteByte('1')
			} else {
				sb.WriteByte('0')
			}
		}

		// build ASCII frame string and send it, get raw string response
		resp, err := client.sendASCII(buildASCII(client.timer, cmdWrite, subcBit, sb.String()))
		if err != nil {
			return err
		}

		// validate response end code only, write has no payload to parse
		_, err = checkASCII(resp)
		return err

	default:
		return connErr("unsupported mode")
	}
}