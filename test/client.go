package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
)

func parseSend(str string) string {

	// ECHO hey -> *2\r\n$4\r\nECHO\r\n$3\r\nhey\r\n

	arr := strings.Split(str, " ")
	res := ""

	res += "*" + strconv.Itoa(len(arr)) + "\r\n"

	for i := 0; i < len(arr); i++ {
		res += "$" + strconv.Itoa(len(arr[i])) + "\r\n" + arr[i] + "\r\n"
	}
	return res
}

func main() {
	conn, err := net.Dial("tcp", ":6379")

	if err != nil {
		fmt.Println("Client failed to connect to server: ", err.Error())
		os.Exit(1)
	}

	defer conn.Close()

	fmt.Println("Connection to port 6379 success!")
	scanner := bufio.NewScanner(os.Stdin)
	var str string

	for {
		fmt.Print("custom-redis> ")

		if scanner.Scan() {
			str = scanner.Text()
		} else {
			os.Exit(1)
		}

		str = parseSend(str)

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
		// fmt.Printf("%d bytes read from port buffer: ", new)
		str := string(read_b[:new])
		if string(str[0]) != "-" {
			fmt.Println(str[1:])
		} else {
			fmt.Println("Command error, please try again")
		}
		if str == "q" {
			break
		}
		fmt.Println(str)

	}
}
