package ch03

import (
	"io"
	"net"
	"testing"
)

// testing the “connect + close” lifecycle
func TestDial(t *testing.T){
	// Creates a TCP listener on localhost.
	// Port 0 allows the OS to pick any port
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil{
		t.Fatal(err)
	}

	// done is used to signal when goroutines are finished
	// this test uses it so the main function can "wait"
	// for background goroutines to exit cleanly before ending
	done := make(chan struct{})

	// this goroutine acts like a TCP server. 
	// It "sits" in a loop accepting incoming connections
	// essentially creates the "server"
	go func ()  {
		// When gorountine exits, this signals done once. 
		defer func ()  {
			done <- struct{}{}
		}()

		for{
			// Accept() waits until a client connects 
			conn, err := listener.Accept()
			if err != nil {
				// If listener gets closed, Accept() returns an error and we exit the loop. 
				t.Log(err)
				return
			}

			// We want to spin up a goroutine for each new client connection
			// Standard pattern for concurrent servers. 
			go func (c net.Conn)  {

				defer func ()  {
					c.Close()
					done <- struct{}{}
				}()
				// Buffer used to read bytes from the client connection
				buf := make([]byte, 1024)

				for {
					// Read blocks until: 
					// - data arrives
					// - or the connection is closed
					n, err := c.Read(buf)
					if err != nil{
						// io.EOF means the client closed the connection normally
						// Any other error is unexpected
						if err != io.EOF{
							t.Error(err)
						}
						return
					}
					// If data was recevied, log it. 
					// (In this test, no data is ever sent, so this usually won't run.)
					t.Logf("received: %q", buf[:n])
				}
			}(conn)
				
			
		}
	}()
	// -- CLIENT SIDE OF THE TEST --
	
	// Dial the server using the listener's actual address. 
	// this connects to the random port that the OS chose earlier
	conn, err := net.Dial("tcp", listener.Addr().String())
	if err != nil{
		t.Fatal(err)
	}

	// Immediately close the client connection
	// this will cause the server-side Read() to return io.EOF
	conn.Close()

	// Wait for the connection handler goroutine to finish. 
	// (It signals done when it returns)
	<- done

	// Close the listener
	// This will cuase listener.Accept() to reurn an error
	listener.Close()

	// Wait for the server Accept loop gorouting to finish
	<- done
}