package main

import (
	"fmt"
	"net"
	"os"
)

func parseCRLF(str string) string {
	// *2\r\n$4\r\nECHO\r\n$3\r\nhey\r\n
	runes := []rune(str)

	res := []rune("")
	i := 0
	for i < len(runes) {
		if runes[i] == '\\' && i+1 < len(runes) {
			if runes[i+1] == 'r' {
				res = append(res, '\r')
			} else if runes[i+1] == 'n' {
				res = append(res, '\n')
			}
			i += 2
		} else {
			res = append(res, runes[i])
			i += 1
		}
	}

	return string(res)
}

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

		str = parseCRLF(str)

		// fmt.Println(str)

		b := []byte(str)
		_, err := conn.Write(b)
		if err != nil {
			fmt.Println("Server is out!")
			break
		}

		read_b := make([]byte, 64)
		new, err := conn.Read(read_b)
		if err != nil {
			continue
		}
		fmt.Printf("%d bytes read from port buffer: ", new)
		str := string(read_b[:new])
		if str == "q" {
			break
		}
		fmt.Println(str)

	}
}
