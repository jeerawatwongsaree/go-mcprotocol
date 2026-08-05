package mcprotocol

import (
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"strconv"
	"time"
)

/*
Header Mode Binary
-------------------------------
header frame เป็นค่าคงที่ตาม datasheet อาจเปลี่ยนกรณีหลาย station,pc,network
ในทีนี้ใช้ network เดียวกันและใช้ 3E frame ให้ใช้ตามนี้ได้เลย
*/
var binaryHeader = []byte{
	0x50, // Subheader 3E frame
	0x00, // Subheader 3E frame
	0x00, // Network number (own station)
	0xFF, // PC number (own CPU)
	0xFF, // request destination module I/O number (own CPU)
	0x03, // request destination module I/O number (own CPU)
	0x00, // request destination module station number (own station)
}

/*
Header Mode ASCII
-------------------------------
** แปลงจาก binary header เป็น ascii header ได้ แปลงจาก hex to ascii ได้เลย แปลงกลับได้
header frame เป็นค่าคงที่ตาม datasheet อาจเปลี่ยนกรณีหลาย station,pc,network
ในทีนี้ใช้ network เดียวกันและใช้ 3E frame ให้ใช้ตามนี้ได้เลย
*/
const asciiHeader = "500000FF03FF00"

/*
**Binary mode** Build Frame
[Header (7 byte)] [Payload Length (2 byte)] [Timer (2 byte)] [CMD (2 byte)] [Sub CMD (2 byte)] [Body (not fix, by request)]

- Header (7 byte) 	: byte 0  - 6
- Payload Length 	: byte 7  - 8
- Timer 			: byte 9  - 10
- CMD				: byte 11 - 12
- Sub CMD			: byte 13 - 14
- Body				: byte 15 - ...

binary.LittleEndian.PutUint16 = ให้เอาตำแหน่ง byte น้อยขึ้นก่อน
*/
func buildBinary(timer uint16, cmd uint16, subcmd uint16, body []byte) []byte {
	// create payload (6 byte)
	payload := make([]byte, 6+len(body))               // create empty 6 + body length (byte)
	binary.LittleEndian.PutUint16(payload[0:], timer)  // append timer (byte 0 - 1)
	binary.LittleEndian.PutUint16(payload[2:], cmd)    // append cmd (byte 2 - 3)
	binary.LittleEndian.PutUint16(payload[4:], subcmd) // append subcmd (byte 4 - 5)

	// append body after payload
	copy(payload[6:], body)

	// create frame (9 byte = header 7 byte, payload length 2 byte)
	frame := make([]byte, 9+len(payload))

	// copy header to frame (byte 0 - 6)
	copy(frame[:7], binaryHeader)

	// append frame payload lenth (byte 7 - 8)
	binary.LittleEndian.PutUint16(frame[7:], uint16(len(payload)))

	// copy payload after frame (byte 9 - ...)
	copy(frame[9:], payload)

	return frame
}

/*
**ASCII mode** Build Frame
โครงสร้าง (เป็น "ตัวอักษร" ทั้งหมด ไม่ใช่ไบต์ดิบเหมือนฝั่ง binary):

[Header (ascHdr)] [Inner Length (4 char hex)] [Timer (4 char hex)] [CMD (4 char hex)] [Sub CMD (4 char hex)] [Body (string, not fix)]

- Header       : คงที่ที่กำหนดไว้
- Inner Length : 4 ตัวอักษร hex (%04X) = ความยาวของ "inner" ทั้งหมด (เป็นจำนวนตัวอักษร ไม่ใช่ไบต์)
- Timer        : 4 ตัวอักษร hex (%04X)
- CMD          : 4 ตัวอักษร hex (%04X)
- Sub CMD      : 4 ตัวอักษร hex (%04X)
- Body         : string ต่อท้ายตรงๆ ตามที่รับเข้ามา
*/
func buildASCII(timer uint16, cmd uint16, subcmd uint16, body string) string {
	// time + cmd + subcmd + body
	inner := fmt.Sprintf("%04X%04X%04X%s", timer, cmd, subcmd, body)

	// ascii header + length + inner
	return asciiHeader + fmt.Sprintf("%04X", len(inner)) + inner
}

/*
Transfer binary mode
*/
func transferBinary(conn net.Conn, frame []byte) ([]byte, error) {
	// Write frame เพื่อส่ง frame ไปผ่าน net TCP แนบ frame เพื่อ request
	if _, err := conn.Write(frame); err != nil {
		return nil, connErr("send: " + err.Error())
	}

	// read header
	// อ่าน header เพื่อดูว่า body ยาวแค่ไหน plc จะ response กลับมาที่ header ที่ byte 7 - 8
	header := make([]byte, 9)
	if _, err := io.ReadFull(conn, header); err != nil {
		return nil, connErr("receive header: " + err.Error())
	}

	// read body
	// สร้างและอ่าน body ตามจำนวน byte ที่ plc แจ้งมา
	body := make([]byte, int(binary.LittleEndian.Uint16(header[7:])))
	if _, err := io.ReadFull(conn, body); err != nil {
		return nil, connErr("receive body: " + err.Error())
	}

	return append(header, body...), nil
}

/*
Transfer ASCII mode
*/
func transferASCII(conn net.Conn, frame string) (string, error) {
	// ส่ง frame (string) ออกไปทาง TCP connection, แปลงเป็น []byte ก่อนเขียน
	if _, err := conn.Write([]byte(frame)); err != nil {
		return "", connErr("send: " + err.Error())
	}

	// อ่าน header กลับมาแบบ fixed length 18 byte
	// เพื่อดึงข้อมูล length ของ body ที่ PLC จะ response ตามมา
	hdr := make([]byte, 18)
	if _, err := io.ReadFull(conn, hdr); err != nil {
		return "", connErr("recv header: " + err.Error())
	}

	// ดึง length field จาก byte 14-17 ของ header (4 ตัวอักษร hex)
	// แล้วแปลงจาก hex string เป็นตัวเลข (base 16) เพื่อรู้ว่าต้องอ่าน body ต่ออีกกี่ byte
	n, err := strconv.ParseUint(string(hdr[14:18]), 16, 16)
	if err != nil {
		return "", connErr("invalid response length")
	}

	// สร้าง buffer ขนาดตามค่า n ที่ได้ แล้วอ่าน body ให้ครบตามจำนวนนั้น
	body := make([]byte, int(n))
	if _, err := io.ReadFull(conn, body); err != nil {
		return "", connErr("recv body: " + err.Error())
	}

	return string(hdr) + string(body), nil
}

/*
Apply deadline
---------------------------
กำหนด deadline ตาม timeout
*/
func (client *Client3E) applyDeadline() {
	if client.timeout > 0 {
		// set timeout
		client.conn.SetDeadline(time.Now().Add(client.timeout))
	} else {
		// if timeout lessthan 0 then no timeout
		client.conn.SetDeadline(time.Time{})
	}
}

/*
Send Binary frame
*/
func (client *Client3E) sendBinary(frame []byte) ([]byte, error) {
	// Lock และจองคิว Unlock เมื่อทำงานจบ function
	client.mu.Lock()
	defer client.mu.Unlock()

	// check is connected?
	if client.conn == nil {
		return nil, connErr("not connected")
	}

	// set Deadline timeout
	client.applyDeadline()

	// Transfer binary
	return transferBinary(client.conn, frame)
}

/*
Send ACII frame
*/
func (client *Client3E) sendASCII(frame string) (string, error) {
	// Lock และจองคิว Unlock เมื่อทำงานจบ function
	client.mu.Lock()
	defer client.mu.Unlock()

	// check is connected?
	if client.conn == nil {
		return "", connErr("not connected")
	}

	// set Deadline timeout
	client.applyDeadline()

	// Transfer ASCII
	return transferASCII(client.conn, frame)
}

/*
Binary body
*/
func (c *Client3E) binaryBody(device string, start int, count int) ([]byte, error) {
	// create 6 byte
	b := make([]byte, 6)

	// copy address binary to b
	copy(b, addressBinary(device, start))

	// litter endian sort byte
	binary.LittleEndian.PutUint16(b[4:], uint16(count))

	return b, nil
}

/*
ASCII body
*/
func (c *Client3E) asciiBody(device string, start int, count int) (string, error) {
	// build body ASCII,
	addr, err := addressASCII(device, start)
	if err != nil {
		return "", err
	}
	return addr + fmt.Sprintf("%04x", count), nil
}

/*
Check binary response data
*/
func checkBinary(data []byte) ([]byte, error) {
	// min byte response is 11 = header 7 + length 2 + end code 2
	if len(data) < 11 {
		return nil, connErr(fmt.Sprintf("short response (%d bytes)", len(data)))
	}

	// read end code from byte 9 - 10
	if ec := binary.LittleEndian.Uint16(data[9:]); ec != 0 {
		return nil, &MCProtocolError{EndCode: ec}
	}

	// return raw data
	return data[11:], nil
}

/*
check ASCII response data
*/
func checkASCII(data string) (string, error) {
	if len(data) < 22 {
		return "", connErr(fmt.Sprintf("short response (%d chars)", len(data)))
	}

	ec, err := strconv.ParseUint(data[18:22], 16, 16)

	if err != nil {
		return "", connErr("invalid end code in response")
	}

	if ec != 0 {
		return "", &MCProtocolError{EndCode: uint16(ec)}
	}

	return data[22:], nil
}