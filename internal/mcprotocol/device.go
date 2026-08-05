package mcprotocol

import (
	"fmt"
	"strconv"
)

/*
	Last updated 2026-07-30
	Reference =>>> https://dl.mitsubishielectric.com/dl/fa/document/manual/plc/sh080008/sh080008ab.pdf
	Page 70
*/

/*
**ModeBinary**
Device code list **MELSEC-Q/L series** commands (subcommand: 0000, 0001)
-------------------------------
**ModeBinary**
แมปค่า device ใน PLC ให้ตรงตาม data sheet **MELSEC-Q/L series**
*/
var binaryCode = map[string]byte{
	"SM":  0x91,
	"SD":  0xA9,
	"X":   0x9C,
	"Y":   0x9D,
	"M":   0x90,
	"L":   0x92,
	"F":   0x93,
	"V":   0x94,
	"B":   0xA0,
	"D":   0xA8,
	"W":   0xB4,
	"TS":  0xC1,
	"TC":  0xC0,
	"TN":  0xC2,
	"STS": 0xC7,
	"STC": 0xC6,
	"STN": 0xC8,
	"CS":  0xC4,
	"CC":  0xC3,
	"CN":  0xC5,
	"SB":  0xA1,
	"SW":  0xB5,
	"S":   0x98,
	"DX":  0xA2,
	"DY":  0xA3,
	"Z":   0xCC,
	"R":   0xAF,
	"ZR":  0xB0,
}

/*
**ModeASCII**
Device code list **MELSEC-Q/L series** commands (subcommand: 0000, 0001)
Note: The ASCII device values must be remapped according to the datasheet. If a device value is not defined in the mapping, use the device value as received.
-------------------------------
**ModeASCII**
แมปค่า device ใน PLC ให้ตรงตาม manual **MELSEC-Q/L series**
Note: ต้อง map ค่า device ของ ASCII ใหม่ให้ตรงตาม data sheet ถ้าเป็นค่าอื่นที่ไม่ได้ map ให้ใช้ค่า device ตามค่าที่ส่งมาได้เลย
*/
var deviceASCIIAlias = map[string]string{
	"STC": "SC",
	"STS": "SS",
	"STN": "SN",
}

/*
**ModeASCII**
Defines whether each device address is represented
--------------------------------
**ModeASCII**
กำหนดรูปแบบการอ้างอิง Address ของแต่ละ Device
*/
var notaion = map[string]int{
	"SM":  10,
	"SD":  10,
	"X":   16,
	"Y":   16,
	"M":   10,
	"L":   10,
	"F":   10,
	"V":   10,
	"B":   16,
	"D":   10,
	"W":   16,
	"TS":  10,
	"TC":  10,
	"TN":  10,
	"STS": 10,
	"STC": 10,
	"STN": 10,
	"CS":  10,
	"CC":  10,
	"CN":  10,
	"SB":  16,
	"SW":  16,
	"S":   10,
	"DX":  16,
	"DY":  16,
	"Z":   10,
	"R":   10,
	"ZR":  16,
}

/*
DeviceKind
1. Word (-32,768 - 32,767)
2. Bit (0, 1)
*/
type DeviceKind int

const (
	KindBit DeviceKind = iota
	KindWord
)

/*
deviceKind แมปว่าแต่ละ device เป็น Bit หรือ Word ตาม datasheet MELSEC-Q/L series
- Bit  = contact/coil (ON/OFF)
- Word = register/current value
*/
var deviceKind = map[string]DeviceKind{
	"SM":  KindBit,
	"SD":  KindWord,
	"X":   KindBit,
	"Y":   KindBit,
	"M":   KindBit,
	"L":   KindBit,
	"F":   KindBit,
	"V":   KindBit,
	"B":   KindBit,
	"D":   KindWord,
	"W":   KindWord,
	"TS":  KindBit,
	"TC":  KindBit,
	"TN":  KindWord,
	"STS": KindBit,
	"STC": KindBit,
	"STN": KindWord,
	"CS":  KindBit,
	"CC":  KindBit,
	"CN":  KindWord,
	"SB":  KindBit,
	"SW":  KindWord,
	"S":   KindBit,
	"DX":  KindBit,
	"DY":  KindBit,
	"Z":   KindWord,
	"R":   KindWord,
	"ZR":  KindWord,
}

/*
resolveAddress แปลง address ที่ผู้ใช้พิมพ์ (string) เป็น int
ต้องแปลงตาม notation ของ datasheet ว่าเป็น dex,hex
*/
func resolveAddress(device string, addrStr string) (int, error) {
	base, ok := notaion[device]
	if !ok {
		return 0, fmt.Errorf("mcprotocol: unknown device %q: no notation defined", device)
	}

	val, err := strconv.ParseInt(addrStr, base, 64)

	if err != nil {
		return 0, fmt.Errorf("mcprotocol: invalid address %q for device %q: %w", addrStr, device, err)
	}

	return int(val), nil
}

/*
addressASCII format int → string กลับตาม base ของ device
*/
func addressASCII(device string, address int) (string, error) {
	code := device
	if mapped, ok := deviceASCIIAlias[device]; ok {
		code = mapped
	}

	base, ok := notaion[device]
	if !ok {
		return "", fmt.Errorf("mcprotocol: unknown device %q: no notation defined", device)
	}

	switch base {
	case 10:
		return fmt.Sprintf("%-2s%06d", code, address), nil
	case 16:
		return fmt.Sprintf("%-2s%06X", code, address), nil
	default:
		return "", fmt.Errorf("mcprotocol: unsupported base %d for device %q", base, device)
	}
}

/*
Build address binary format
example D100 => []byte{0x64, 0x00, 0x00, 0xA8}
convert des to raw byte (4byte)
*/
func addressBinary(device string, address int) []byte {
	return []byte{byte(address), byte(address >> 8), byte(address >> 16), binaryCode[device]}
}
