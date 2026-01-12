package s7

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/robinson/gos7"
)

type SafeS7Client struct {
	address string
	handler *gos7.TCPClientHandler
	client  gos7.Client
}

func NewSafeS7Client(ip string) *SafeS7Client {
	handler := newTCPHandler(ip, 0, 1)
	return &SafeS7Client{
		address: ip,
		handler: handler,
		client:  gos7.NewClient(handler),
	}
}

func (c *SafeS7Client) Connect() error {
	// Try Rack 0 Slot 1
	err := c.connectWithRackSlot(0, 1)
	if err == nil {
		return nil
	}

	// Try Rack 0 Slot 2
	return c.connectWithRackSlot(0, 2)
}

func (c *SafeS7Client) connectWithRackSlot(rack, slot int) error {
	if c.handler != nil {
		_ = c.handler.Close()
	}
	handler := newTCPHandler(c.address, rack, slot)
	c.handler = handler
	c.client = gos7.NewClient(handler)
	return c.handler.Connect()
}

func newTCPHandler(address string, rack, slot int) *gos7.TCPClientHandler {
	handler := gos7.NewTCPClientHandler(address, rack, slot)
	handler.Timeout = 2 * time.Second
	handler.IdleTimeout = 2 * time.Second
	return handler
}

func (c *SafeS7Client) Close() {
	if c.handler != nil {
		_ = c.handler.Close()
	}
}

// GetOrderCode reads SZL 0x0011 index 0x0000 to get Order Code
func (c *SafeS7Client) GetOrderCode() (string, error) {
	info, err := c.client.GetOrderCode()
	if err != nil {
		return "", err
	}
	code := strings.TrimSpace(info.Code)
	if info.V1 != 0 || info.V2 != 0 || info.V3 != 0 {
		code = strings.TrimSpace(code)
		if code != "" {
			code += " V" + strconv.Itoa(int(info.V1)) + "." + strconv.Itoa(int(info.V2)) + "." + strconv.Itoa(int(info.V3))
		}
	}
	return cleanString(code), nil
}

// CheckLegacy200Smart attempts to read DB1.DBW0
func (c *SafeS7Client) CheckLegacy200Smart() bool {
	defer func() {
		if r := recover(); r != nil {
			// Recover from panic during read
		}
	}()

	buf := make([]byte, 2)
	// Read DB1, Start 0, Size 2
	err := c.client.AGReadDB(1, 0, 2, buf)
	return err == nil
}

func cleanString(s string) string {
	var b strings.Builder
	for _, r := range s {
		// Keep alphanumeric, hyphen, space
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == ' ' {
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}

// IsLockedError checks if an error indicates S7 protection (Password needed)
func IsLockedError(err error) bool {
	if err == nil {
		return false
	}
	var s7err *gos7.S7Error
	if errors.As(err, &s7err) {
		code := int(s7err.High)<<8 | int(s7err.Low)
		switch code {
		case 1, 3, 53825, 53409, 33027, 32769:
			return true
		}
	}

	msg := err.Error()
	lockedHints := []string{
		"Function not authorized for current protection level",
		"Invalid password",
		"No password to set or clear",
		"protection level too low",
		"TCP : Data receive Timeout",
		"CLI : Job Timeout",
		"Timeout when waiting for PLC response",
	}
	for _, hint := range lockedHints {
		if strings.Contains(msg, hint) {
			return true
		}
	}
	return false
}
