package main

import (
	"fmt"
	"net"
)

func main(){
	listener, err := net.Listen("tcp", "127.0.0.1:8080")
	if err != nil {
		 panic(err)
	}

	fmt.Println("Server listening to on port: 8080")

	for{
		conn, err := listener.Accept()
		if err != nil {
		 	continue
		}
		handleConnection(conn)
	}
}

func handleConnection(conn net.Conn){
	defer conn.Close()

	buffer := make([]byte, 1024)
	n, _ := conn.Read(buffer)
	
	fmt.Println("Received:", string(buffer[:n]))

	conn.Write([]byte("Hello from server"))
}