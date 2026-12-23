package main

import "testing"

func TestListenAddrFromEnv(t *testing.T) {
	t.Setenv("SWAP_LISTEN_ADDR", "")
	if got := listenAddrFromEnv(); got != ":8081" {
		t.Fatalf("default listen addr = %q want :8081", got)
	}

	t.Setenv("SWAP_LISTEN_ADDR", " 127.0.0.1:18081 ")
	if got := listenAddrFromEnv(); got != "127.0.0.1:18081" {
		t.Fatalf("custom listen addr = %q want 127.0.0.1:18081", got)
	}
}
