// Package api is the terminal's only connection to the automation service.
package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Client struct {
	base string
	http *http.Client
}

func New(base string) (*Client, error) {
	u, err := url.Parse(base)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return nil, errors.New("expected an HTTP or HTTPS server URL")
	}
	return &Client{strings.TrimRight(base, "/"), &http.Client{Timeout: 5 * time.Second}}, nil
}

type Input struct {
	Name   string `json:"name"`
	Status string `json:"status,omitempty"`
	Config string `json:"config_json"`
}

type Machine struct {
	ID uint
	Input
	Runs                 int       `json:"simulated_runs"`
	Last                 time.Time `json:"last_simulated"`
	CreatedAt, UpdatedAt time.Time
}

const machines = "/api/v1/machines"

func (c *Client) request(ctx context.Context, method, path string, in *Input, out any) error {
	var body bytes.Buffer
	if in != nil {
		if err := json.NewEncoder(&body).Encode(in); err != nil {
			return err
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, &body)
	if err != nil {
		return err
	}
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	dec := json.NewDecoder(res.Body)
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		var detail struct{ Error string }
		if dec.Decode(&detail) != nil || detail.Error == "" {
			detail.Error = http.StatusText(res.StatusCode)
		}
		return fmt.Errorf("HTTP %d: %s", res.StatusCode, detail.Error)
	}
	if out != nil {
		return dec.Decode(out)
	}
	return nil
}

func (c *Client) Health(ctx context.Context) error {
	var res struct{ Status string }
	if err := c.request(ctx, "GET", "/health", nil, &res); err != nil {
		return err
	}
	if res.Status != "OK" {
		return fmt.Errorf("health check returned %q", res.Status)
	}
	return nil
}
func (c *Client) List(ctx context.Context) ([]Machine, error) {
	var items []Machine
	err := c.request(ctx, "GET", machines, nil, &items)
	return items, err
}
func path(id uint) string { return fmt.Sprintf("%s/%d", machines, id) }
func (c *Client) Create(ctx context.Context, in Input) (Machine, error) {
	var m Machine
	err := c.request(ctx, "POST", machines, &in, &m)
	return m, err
}
func (c *Client) Update(ctx context.Context, id uint, in Input) (Machine, error) {
	var m Machine
	err := c.request(ctx, "PUT", path(id), &in, &m)
	return m, err
}
func (c *Client) Delete(ctx context.Context, id uint) error {
	return c.request(ctx, "DELETE", path(id), nil, nil)
}
