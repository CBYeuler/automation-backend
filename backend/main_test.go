package main

import (
	"context"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/CBYeuler/automation-backend/backend/simulation"
	"github.com/stretchr/testify/require"
)

func TestShutdown(t *testing.T) {
	for _, tc := range []struct {
		name    string
		timeout time.Duration
	}{{"drain", 3 * time.Second}, {"force close", 20 * time.Millisecond}} {
		t.Run(tc.name, func(t *testing.T) {
			listener, err := net.Listen("tcp", "127.0.0.1:0")
			require.NoError(t, err)
			defer listener.Close()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			entered := make(chan struct{})
			release := make(chan struct{})
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				close(entered)
				select {
				case <-release:
					w.WriteHeader(http.StatusNoContent)
				case <-r.Context().Done():
				}
			})
			result := make(chan error, 1)
			go func() { result <- serve(ctx, listener, handler, simulation.NewMachineSimulator(nil), tc.timeout) }()
			status := make(chan int, 1)
			go func() {
				client := http.Client{Timeout: 4 * time.Second}
				resp, err := client.Get("http://" + listener.Addr().String())
				if err != nil {
					status <- 0
					return
				}
				resp.Body.Close()
				status <- resp.StatusCode
			}()
			select {
			case <-entered:
			case <-time.After(3 * time.Second):
				t.Fatal("request did not start")
			}
			cancel()
			if tc.name == "drain" {
				require.Eventually(t, func() bool {
					conn, err := net.DialTimeout("tcp", listener.Addr().String(), 100*time.Millisecond)
					if err != nil {
						return true
					}
					conn.Close()
					return false
				}, time.Second, 5*time.Millisecond)
				close(release)
				require.Equal(t, 204, <-status)
				require.NoError(t, <-result)
			} else {
				require.ErrorIs(t, <-result, context.DeadlineExceeded)
				require.Zero(t, <-status)
			}
		})
	}
}
