package adapters

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	"commerce360/backend/internal/cache"
)

// RESPClient speaks the Redis Serialization Protocol (RESP2) directly over TCP
// so Commerce360 can connect to Redis, Valkey, Dragonfly, EmberDB, Garnet, or KeyDB
// without external driver dependencies.
type RESPClient struct {
	addr    string
	timeout time.Duration
}

func NewRESPClient(addr string) *RESPClient {
	if addr == "" {
		addr = "localhost:6379"
	}
	return &RESPClient{addr: addr, timeout: 2 * time.Second}
}

func (r *RESPClient) exec(ctx context.Context, args ...string) (string, error) {
	var d net.Dialer
	d.Timeout = r.timeout
	conn, err := d.DialContext(ctx, "tcp", r.addr)
	if err != nil {
		return "", err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(r.timeout))

	var b strings.Builder
	fmt.Fprintf(&b, "*%d\r\n", len(args))
	for _, a := range args {
		fmt.Fprintf(&b, "$%d\r\n%s\r\n", len(a), a)
	}
	if _, err := conn.Write([]byte(b.String())); err != nil {
		return "", err
	}

	reader := bufio.NewReader(conn)
	line, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	line = strings.TrimRight(line, "\r\n")
	if line == "" {
		return "", errors.New("empty RESP response")
	}

	switch line[0] {
	case '+':
		return line[1:], nil
	case '-':
		return "", errors.New(line[1:])
	case ':':
		return line[1:], nil
	case '$':
		n, _ := strconv.Atoi(line[1:])
		if n < 0 {
			return "", cache.ErrCacheMiss
		}
		buf := make([]byte, n+2)
		if _, err := reader.Read(buf); err != nil {
			return "", err
		}
		return string(buf[:n]), nil
	default:
		return line, nil
	}
}

func (r *RESPClient) Ping(ctx context.Context) error {
	_, err := r.exec(ctx, "PING")
	return err
}

func (r *RESPClient) Get(ctx context.Context, key string) (string, error) {
	return r.exec(ctx, "GET", key)
}

func (r *RESPClient) Set(ctx context.Context, key string, value string, ttl time.Duration) error {
	if ttl > 0 {
		secs := strconv.Itoa(int(ttl.Seconds()))
		if secs == "0" {
			secs = "1"
		}
		_, err := r.exec(ctx, "SET", key, value, "EX", secs)
		return err
	}
	_, err := r.exec(ctx, "SET", key, value)
	return err
}

func (r *RESPClient) Delete(ctx context.Context, key string) error {
	_, err := r.exec(ctx, "DEL", key)
	return err
}
