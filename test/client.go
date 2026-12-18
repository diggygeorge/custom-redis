package main

import (
	"fmt"
	"net"
	"os"
)

func main() {
	conn, err := net.Dial("tcp", ":6379")

	if err != nil {
		fmt.Println("Client failed to connect to server: ", err.Error())
		os.Exit(1)
	}

	defer conn.Close()

	fmt.Println("Connection to port 6379 success!")
	var str string
	for {
		fmt.Print("custom-redis> ")
		// Note: Does multiple scans for multiple words
		fmt.Scan(&str)

		b := []byte(str)
		_, err := conn.Write(b)
		if err != nil {
			fmt.Println("Server is out!")
			break
		}
		//fmt.Printf("%d bytes written to port buffer!\n", n)

		read_b := make([]byte, 64)
		new, err := conn.Read(read_b)
		if err != nil {
			continue
		}
		//fmt.Printf("%d bytes read from port buffer!\n", new)
		str := string(read_b[:new])
		if str == "quit" {
			break
		}
		fmt.Println(str)
	}

}
