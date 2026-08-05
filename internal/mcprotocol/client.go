package mcprotocol

import (
	"fmt"
	"net"
	"sync"
	"time"
)

/*
Structure for use connect MC Protocol (TCP)
-------------------------
Structure ที่จะส่ง request ไปที่ PLC, MC Protocol (TCP)
*/
type Client3E struct {
	mu      sync.Mutex
	host    string
	port    int
	mode    Mode
	timeout time.Duration
	timer   uint16
	conn    net.Conn
}

/*
New3EClient create a new 3E frame client.
**Call connect before use.**
------------------------------
New3EClient สร้างเฟรม 3E ก่อน connect net
**เรียกใช้ก่อนเรียก connect net**
*/
func NewClient3E(host string, port int, mode Mode) (*Client3E, error) {
	if host == "" {
		return nil, fmt.Errorf("host can not be empty")
	}
	if port == 0 {
		return nil, fmt.Errorf("port can not be zero")
	}
	if !mode.IsValid() {
		return nil, fmt.Errorf("invalid mode: %d", mode)
	}

	return &Client3E{
		host:    host,				// host
		port:    port,				// port
		mode:    mode,				// mode for transfer data by MC Protocol
		timeout: 5 * time.Second,	// timeout at worker side **timeout worker side = 5 second**
		timer:   0x0010,			// timeout at host site (1 unit = 250ms), 0x0010 (hex) => 16 (des) = 16 * 250ms = 4000ms = **timeout host side = 4 second**
	}, nil
}
