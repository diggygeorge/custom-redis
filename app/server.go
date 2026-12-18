package main

import (
	"fmt"
	"net"
	"os"
	"strconv"
)

func main() {

	l, err := net.Listen("tcp", ":6379")
	if err != nil {
		fmt.Println("Failed to bind to port 6379: ", err.Error())
		os.Exit(1)
	}

	isEcho := false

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
				command := string(b[:n])
				fmt.Printf(command + "\n")

				if err != nil {
					fmt.Printf("Quit\n")
					fmt.Printf("Error: %s\n", err.Error())
					return
				}

				if isEcho {
					//fmt.Printf("Echo command received: %s\n", command)
					resp := []byte("$" + strconv.Itoa(len(command)) + "\r\n" + command + "\r\n")
					c.Write(resp)
					isEcho = false
					continue
				} else if command == "q" {
					fmt.Println("Connection quit!\n")
					return
				}

				if command == "PING" {
					resp := []byte("PONG\r\n")
					c.Write(resp)
				} else if command == "ECHO" {
					isEcho = true
				}
			}

		}(conn)
	}
}
