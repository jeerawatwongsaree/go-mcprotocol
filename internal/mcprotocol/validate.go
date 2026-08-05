package mcprotocol

import (
	"fmt"
	"strings"
)

func (c *Client3E) validate(device string, start int, count int) (string, error) {
	dev := strings.ToUpper(device)
	if _, ok := binaryCode[dev]; !ok {
		return "", fmt.Errorf("unsupported device %q", device)
	}
	if start < 0 {
		return "", fmt.Errorf("start must be >= 0, got %d", start)
	}
	if count <= 0 {
		return "", fmt.Errorf("count must be > 0, got %d", count)
	}
	return dev, nil
}