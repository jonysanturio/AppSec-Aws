package main

import (
	"fmt"
	"net"
	"testing"
	"time"
)

func TestReadHeaderTimeout(t *testing.T) {
	start := time.Now()
	conn, err := net.DialTimeout("tcp", "localhost:8080", 10*time.Second)
	if err != nil {
		t.Fatalf("No se pudo conectar: %v", err)
	}
	defer conn.Close()

	_ = conn.SetReadDeadline(time.Now().Add(10 * time.Second))
	buf := make([]byte, 1024)
	n, err := conn.Read(buf)
	elapsed := time.Since(start).Round(time.Millisecond)
	fmt.Printf("n=%d err=%v elapsed=%s\n", n, err, elapsed)
}