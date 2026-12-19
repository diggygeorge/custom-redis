package main

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
)

func parseCommand(command string) ([]string, error) {
	// returns parsed array of command + parameters

	if len(command) == 0 {
		return []string{}, fmt.Errorf("empty string")
	}

	if command == "q" {
		return []string{"q"}, nil
	}

	if string(command[0]) != "*" {
		return []string{}, fmt.Errorf("no prefix found")
	}

	keys := strings.Split(command, "\r\n")

	fmt.Printf("Keys: %s - Length of Keys: %d\n", keys, len(keys))

	numParameters, err := strconv.Atoi(keys[0][1:])
	if err != nil {
		return []string{}, fmt.Errorf("number of parameters missing or invalid\n")
	}

	if len(keys)-1 != numParameters*2+1 {
		// last element of keys is "" because \r\n at end of string
		fmt.Printf("Number of Parameters: %d\n", numParameters)
		return []string{}, fmt.Errorf("Number of keys don't match number of parameters")
	}

	res := []string{}

	for i := 0; i < numParameters; i++ {
		byteStr := keys[(i+1)*2-1]
		value := keys[(i+1)*2]

		// if numbytes doesn't start with a dollar sign
		if string(byteStr[0]) != "$" {
			return []string{}, fmt.Errorf("no byte prefix detected")
		}

		numBytes, err := strconv.Atoi(byteStr[1:])
		if err != nil {
			return []string{}, fmt.Errorf("byte value int conversion failed")
		}

		if len(value) != numBytes {
			return []string{}, fmt.Errorf("value does not match length of bytes")
		}

		res = append(res, value)

	}

	return res, nil
}

func main() {

	l, err := net.Listen("tcp", ":6379")
	if err != nil {
		fmt.Println("Failed to bind to port 6379: ", err.Error())
		os.Exit(1)
	}

	m := make(map[string]string)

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

				if err != nil {
					fmt.Printf("Quit\n")
					fmt.Printf("Error: %s\n", err.Error())
					return
				}

				rawCommand := string(b[:n])
				// fmt.Printf(rawCommand + "\n")

				// parse command
				// example: *2\r\n$4\r\nECHO\r\n$3\r\nhey\r\n -> [ECHO, hey]
				// example 2: *3\r\n$3\r\nSET\r\n$1\r\nA\r\n$5\r\nhello\r\n -> [SET, A, hello]

				commandArr, err := parseCommand(rawCommand)

				if err != nil {
					fmt.Printf("Error parsing command: %s", err.Error())
					c.Write([]byte("Unknown\r\n"))
					continue
				}
				if commandArr[0] == "q" {
					resp := []byte("q")
					c.Write(resp)
				} else if commandArr[0] == "PING" {
					resp := []byte("+PONG\r\n")
					c.Write(resp)
				} else if strings.ToLower(commandArr[0]) == "echo" {
					resp := []byte("$" + strconv.Itoa(len(commandArr[1])) + "\r\n" + commandArr[1] + "\r\n")
					c.Write(resp)
				} else if commandArr[0] == "SET" {
					if len(commandArr) < 3 {
						c.Write([]byte("Need 3 parameters\r\n"))
					}
					key := commandArr[1]
					value := commandArr[2]

					m[key] = value
					resp := []byte("+OK\r\n")
					c.Write(resp)
				} else if commandArr[0] == "GET" {
					if len(commandArr) < 2 {
						c.Write([]byte("Need 2 parameters\r\n"))
					}
					key := commandArr[1]

					value, ok := m[key]
					if ok == false {
						resp := []byte("-1\r\n")
						c.Write(resp)
					} else {
						resp := []byte("$" + strconv.Itoa((len(value))) + "\r\n" + value + "\r\n")
						c.Write(resp)
					}
				} else {
					c.Write([]byte("Excluded\r\n"))
				}
			}

		}(conn)
	}
}
