// Package daemon is a HMAC-authenticated client for the local caOS daemon
// unix socket (ported from call/src/daemon/socket.js).
package daemon

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
)

// Client is a connection to the daemon unix socket.
type Client struct {
	conn   net.Conn
	secret string
}

// Connect dials the daemon unix socket at path with the given HMAC secret.
func Connect(path, secret string) (*Client, error) {
	conn, err := net.Dial("unix", path)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to daemon: %w", err)
	}
	return &Client{conn: conn, secret: secret}, nil
}

// New wraps an existing connection with the given HMAC secret.
func New(conn net.Conn, secret string) *Client {
	return &Client{conn: conn, secret: secret}
}

// MessageHash computes the HMAC-SHA256 hash of a payload with the secret.
func MessageHash(secret string, data any) string {
	b, _ := json.Marshal(data)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(b)
	return hex.EncodeToString(mac.Sum(nil))
}

// Emit sends an event with an attached HMAC hash to the daemon.
func (c *Client) Emit(event string, data map[string]any) error {
	data["hash"] = MessageHash(c.secret, data)
	payload, err := json.Marshal(map[string]any{"event": event, "data": data})
	if err != nil {
		return err
	}
	_, err = c.conn.Write(append(payload, '\n'))
	return err
}

// Close closes the underlying connection.
func (c *Client) Close() error {
	if c.conn == nil {
		return nil
	}
	return c.conn.Close()
}
