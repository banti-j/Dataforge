package adapters

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"
)

type HTTPDatabaseProbe struct {
	client *http.Client
}

func NewHTTPDatabaseProbe() *HTTPDatabaseProbe {
	return &HTTPDatabaseProbe{
		client: &http.Client{Timeout: 1200 * time.Millisecond},
	}
}

func (p *HTTPDatabaseProbe) CheckTCP(addr string) bool {
	conn, err := net.DialTimeout("tcp", addr, 800*time.Millisecond)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

func (p *HTTPDatabaseProbe) CheckHTTP(ctx context.Context, url string) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return false
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return false
	}
	_ = resp.Body.Close()
	return resp.StatusCode < 500
}

// ClickHouseQuery executes a read-only SQL query against ClickHouse HTTP API (:8123).
func (p *HTTPDatabaseProbe) ClickHouseQuery(ctx context.Context, baseURL, sql string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/?default_format=JSON", bytes.NewBufferString(sql))
	if err != nil {
		return "", err
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("clickhouse error %d: %s", resp.StatusCode, string(body))
	}
	return string(body), nil
}

// QdrantCollections lists collections from Qdrant REST API (:6333).
func (p *HTTPDatabaseProbe) QdrantCollections(ctx context.Context, baseURL string) (map[string]any, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/collections", nil)
	if err != nil {
		return nil, err
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var out map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return out, nil
}
