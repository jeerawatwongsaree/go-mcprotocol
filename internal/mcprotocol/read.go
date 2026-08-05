package mcprotocol

import (
	"encoding/binary"
	"fmt"
	"strconv"
)

/*
Read Result
1. Word
2. Bit
*/
type ReadResult struct {
	Words []int16
	Bits  []bool
}

/*
Read เป็น entry point กลาง **เช็คจาก deviceKind ของ device ที่ระบุ**
แล้วเรียก ReadWords หรือ ReadBits ให้เองโดยอัตโนมัติ
*/
func (client *Client3E) Read(device string, start string, count int) (ReadResult, error) {
	kind, ok := deviceKind[device]
	if !ok {
		return ReadResult{}, fmt.Errorf("mcprotocol: unknown device %q: no kind defined", device)
	}

	switch kind {
	case KindWord:
		vals, err := client.readWords(device, start, count)
		if err != nil {
			return ReadResult{}, err
		}
		return ReadResult{Words: vals}, nil

	case KindBit:
		bits, err := client.readBits(device, start, count)
		if err != nil {
			return ReadResult{}, err
		}
		return ReadResult{Bits: bits}, nil

	default:
		return ReadResult{}, fmt.Errorf("mcprotocol: unsupported device kind for %q", device)
	}
}

/*
Word : contact/coil (ON/OFF)
(-32,768 - 32,767)
*/
func (client *Client3E) readWords(device string, start string, count int) ([]int16, error) {
	// resolve address string to int
	address, err := resolveAddress(device, start)
	if err != nil {
		return nil, err
	}

	// validate request device address
	device, err = client.validate(device, address, count)
	if err != nil {
		return nil, err
	}

	// allocate result slice
	vals := make([]int16, count)

	switch client.mode {
	case ModeBinary:
		// body
		body, err := client.binaryBody(device, address, count)

		if err != nil {
			return nil, err
		}

		// build binary frame and send it, get raw response
		resp, err := client.sendBinary(buildBinary(client.timer, cmdRead, subcWord, body))

		if err != nil {
			return nil, err
		}

		// validate response and strip header, keep payload only
		raw, err := checkBinary(resp)

		if err != nil {
			return nil, err
		}

		// ensure payload has enough bytes for the requested word count
		if len(raw) < count*2 {
			return nil, connErr(fmt.Sprintf("short payload: expected %d bytes, got %d", count*2, len(raw)))
		}

		// decode each 2-byte word (little-endian)
		for i := range vals {
			vals[i] = int16(binary.LittleEndian.Uint16(raw[i*2:]))
		}

	case ModeASCII:
		// body
		body, err := client.asciiBody(device, address, count)

		if err != nil {
			return nil, err
		}

		// build ASCII frame string and send it, get raw string response
		resp, err := client.sendASCII(buildASCII(client.timer, cmdRead, subcWord, body))

		if err != nil {
			return nil, err
		}

		// validate response and strip header, keep payload only
		raw, err := checkASCII(resp)

		if err != nil {
			return nil, err
		}

		// ensure payload has enough bytes for the requested word count
		if len(raw) < count*4 {
			return nil, connErr(fmt.Sprintf("short payload: expected %d bytes, got %d", count*4, len(raw)))
		}

		// (1 word = 4 hex char) parse to uint16
		for i := range vals {
			v, err := strconv.ParseUint(raw[i*4:(i+1)*4], 16, 16)
			if err != nil {
				return nil, connErr(fmt.Sprintf("invalid word at index %d: %v", i, err))
			}
			vals[i] = int16(v)
		}
	default:
		return nil, err
	}
	return vals, nil
}

/*
Bit  : register/current value
(0, 1)
*/
func (client *Client3E) readBits(device string, start string, count int) ([]bool, error) {
	// resolve address string to int
	address, err := resolveAddress(device, start)
	if err != nil {
		return nil, err
	}

	// validate request device address
	device, err = client.validate(device, address, count)
	if err != nil {
		return nil, err
	}

	// allocate result slice
	bits := make([]bool, count)

	switch client.mode {
	case ModeBinary:
		// body
		body, err := client.binaryBody(device, address, count)

		if err != nil {
			return nil, err
		}

		// build binary frame and send it, get raw response
		resp, err := client.sendBinary(buildBinary(client.timer, cmdRead, subcBit, body))

		if err != nil {
			return nil, err
		}

		// validate response and strip header, keep payload only
		raw, err := checkBinary(resp)

		if err != nil {
			return nil, err
		}

		// each byte packs 2 bits (upper nibble, lower nibble), so expected bytes = ceil(count/2)
		expected := (count + 1) / 2
		if len(raw) < expected {
			return nil, connErr(fmt.Sprintf("short payload: expected %d bytes, got %d", expected, len(raw)))
		}

		// decode 2 bits per byte: even index = upper nibble bit0, odd index = lower nibble bit0
		for i := range bits {
			b := raw[i/2]
			if i%2 == 0 {
				bits[i] = (b>>4)&0x01 != 0
			} else {
				bits[i] = b&0x01 != 0
			}
		}

	case ModeASCII:
		// body
		body, err := client.asciiBody(device, address, count)

		// build ASCII frame string and send it, get raw string response
		resp, err := client.sendASCII(buildASCII(client.timer, cmdRead, subcBit, body))

		if err != nil {
			return nil, err
		}

		// validate response and strip header, keep payload only
		raw, err := checkASCII(resp)

		if err != nil {
			return nil, err
		}

		// ensure payload has enough chars for the requested bit count
		if len(raw) < count {
			return nil, connErr(fmt.Sprintf("short payload: expected %d chars, got %d", count, len(raw)))
		}

		// (1 bit = 1 char '1' or '0') parse to bool
		for i := range bits {
			bits[i] = raw[i] == '1'
		}

	default:
		return nil, err
	}
	return bits, nil
}
