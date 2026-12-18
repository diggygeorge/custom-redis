package main

import (
	"fmt"
	"net"
	"os"
)

func main() {

	l, err := net.Listen("tcp", ":6379")
	if err != nil {
		fmt.Println("Failed to bind to port 6379: ", err.Error())
		os.Exit(1)
	}

	defer l.Close()

	for {
		conn, err := l.Accept() // blocks until a client connects
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			continue
		}
		fmt.Println("Connection accepted!")
		go func(c net.Conn) {
			for {
				b := make([]byte, 4096)
				n, err := c.Read(b)
				if err != nil || string(b[:n]) == "q" {
					fmt.Println("Connection quit!")
					resp := []byte("quit")
					c.Write(resp)

					return
				}

				//fmt.Printf("Buffer: %s\n", b)
				resp := []byte("+PONG\r\n")
				c.Write(resp)
			}
		}(conn)
	}
}
