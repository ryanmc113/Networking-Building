package ch03

import (
	"net"
	"testing"
)

// creates a TCP listener on localhost using a random free port.
func TestListener(t *testing.T){
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil{
		t.Fatal(err)
	}
	defer func ()  {
		_ = listener.Close()
	}()
	t.Logf("boud to %q", listener.Addr())
}