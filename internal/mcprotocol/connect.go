package mcprotocol

import (
	"fmt"
	"net"
)

/*
Connection NET TCP
----------------------
การเชื่อมต่อ NET TCP
*/
func (client *Client3E) Connect() error {

	// Safe for concurent use
	// การใช้งาน concurrency lock เพื่อป้องกันการแก้ไข timeout กลางคัน
	client.mu.Lock()
	timeout := client.timeout
	client.mu.Unlock()

	conn, err := net.DialTimeout("tcp", fmt.Sprintf("%s:%d", client.host, client.port), timeout)
	if err != nil {
		return &MCProtocolConnectionError{msg: "connect: " + err.Error()}
	}

	// Safe for concurent use
	// การใช้งาน concurrency lock เพื่อป้องกันการเชื่อมต่อหลายที่พร้อมกัน
	client.mu.Lock()
	client.conn = conn
	client.mu.Unlock()

	return nil
}

/*
Close connection
*/
func (c *Client3E) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.conn != nil {
		err := c.conn.Close()
		c.conn = nil
		return err
	}
	return nil
}