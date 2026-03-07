package ch03

import (
	"io"
	"net"
	"testing"
	"time"
)



func TestDeadLine(t *testing.T){
	sync := make(chan struct{})

	listerner, err := net.Listen("tcp", "127.0.0.1:")
	if err != nil {
		t.Fatal(err)
	}

	go func ()  {
		conn, err := listerner.Accept()
		if err != nil{
			t.Log(err)
			return
		}
		defer func ()  {
			conn.Close()
			close(sync)
		}()
		// if the connection doesn't finish 
		// reading in 5 second, this will force a fail
		err = conn.SetDeadline(time.Now().Add(5 * time.Second))
		if err != nil{
			t.Error(err)
			return
		}

		buf := make([]byte, 1)
		_, err = conn.Read(buf)
		nErr, ok := err.(net.Error)
		if !ok || !nErr.Timeout(){
			t.Errorf("expected time error: actual: %v", err)
		}

		sync <- struct{}{}

		err = conn.SetDeadline(time.Now().Add(5 * time.Second))
		if err != nil{
			t.Error(err)
			return
		}

		_, err = conn.Read(buf)
		if err != nil{
			t.Error(err)
		}
	}()

	conn, err := net.Dial("tcp", listerner.Addr().String())
	if err != nil{
		t.Fatal(err)
	}
	defer conn.Close()

	<-sync
	_, err = conn.Write([]byte("1"))
	if err != nil{
		t.Fatal(err)
	}

	buf := make([]byte, 1)
	_, err = conn.Read(buf)
	if err != io.EOF {
		t.Errorf("expected sever termination; actual %v", err)
	}
}