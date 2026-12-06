package main

import "testing"

func TestProxyListenAddressUsesLoopback(t *testing.T) {
	if got, want := proxyListenAddress("8080"), "127.0.0.1:8080"; got != want {
		t.Fatalf("proxy listen address = %q, want %q", got, want)
	}
}
