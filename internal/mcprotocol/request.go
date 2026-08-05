package mcprotocol

/*
	**Command**
	Command sent to the PLC to specify whether the operation is Read or Write.
	1.Read
	2.Write

	**Sub Command**
	// Specifies the data unit requested by the command.
	1. Bit	(0,1)
	2. Word (int16)
	---------------------------------
	**Command**
	คำสั่งเพื่อส่งไปเพื่อสั่งให้ว่าจะเลือก "อ่าน" หรือ "เขียน"
	1.Read
	2.Write

	**Sub Command**
	คำสั่งเพื่อบอกว่าคำสั่งที่เรา request ไปเป็นหน่วยอะไร
	1. Bit	(0,1)
	2. Word (int16)
*/
const (
	cmdRead  uint16 = 0x0401
	cmdWrite uint16 = 0x1401
	subcWord uint16 = 0x0000
	subcBit  uint16 = 0x0001
)