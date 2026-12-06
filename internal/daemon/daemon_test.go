package daemon

import (
	"bufio"
	"encoding/json"
	"net"
	"path/filepath"
	"testing"
)

func TestMessageHashDeterministic(t *testing.T) {
	a := MessageHash("secret", map[string]any{"x": 1})
	b := MessageHash("secret", map[string]any{"x": 1})
	if a != b || len(a) != 64 {
		t.Fatalf("hash not deterministic or wrong length: %q", a)
	}
	if MessageHash("other", map[string]any{"x": 1}) == a {
		t.Fatal("different secret should give different hash")
	}
}

func TestConnectAndEmitOverUnixSocket(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.sock")
	ln, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		sc := bufio.NewScanner(conn)
		for sc.Scan() {
			var msg map[string]any
			if err := json.Unmarshal(sc.Bytes(), &msg); err == nil {
				_ = msg
			}
		}
	}()

	c, err := Connect(path, "secret")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	if err := c.Emit("test-event", map[string]any{"foo": "bar"}); err != nil {
		t.Fatal(err)
	}
}
