package mcprotocol

/*
	Communication data code
	-----------------------------
	โหมดที่ใช้ในการรับส่งข้อมูล
*/
type Mode int

const (
	ModeBinary Mode = iota // binary 	(3E/4E) | 3 frame or 4 frame
	ModeASCII              // ASCII 	(3E/4E) | 3 frame or 4 frame
	modeCount              // Sensinel **Must always be at the end.** | **ต้องอยู่ท้ายเสมอ**
)

func (m Mode) IsValid() bool {
	return m >= ModeBinary && m < modeCount
}

/*
	Notation type: Specifies the notation used for the device number.
	-----------------------------
	Notation type: รูปแบบข้อมูลในการกำหนด Device
*/
type Notation int

const (
	Decimal     Notation = iota // DES
	HexaDecimal                 // HEX
)
