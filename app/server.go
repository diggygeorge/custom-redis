package main

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"
)

type StringType int

const (
	Null StringType = iota
	Bulk
	Simple
	Other
)

type Value struct {
	val   string
	timer *time.Timer
}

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

func reply(c net.Conn, resp string, t StringType) {

	switch t {
	case Bulk:
		c.Write([]byte("$" + strconv.Itoa((len(resp))) + "\r\n" + resp + "\r\n"))
	case Simple:
		c.Write([]byte("+" + resp + "\r\n"))
	case Null:
		c.Write([]byte("$-1\r\n"))
	default:
		c.Write([]byte(resp + "\r\n"))
	}
}

func main() {

	l, err := net.Listen("tcp", ":6379")
	if err != nil {
		fmt.Println("Failed to bind to port 6379: ", err.Error())
		os.Exit(1)
	}

	m := make(map[string]*Value)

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
				fmt.Println(commandArr)
				fmt.Printf("Length: %d\n", len(commandArr))

				if err != nil {
					fmt.Printf("Error parsing command: %s", err.Error())
					reply(c, "Unknown", Other)
					continue
				}
				if commandArr[0] == "q" {
					reply(c, "q", Other)
				} else if commandArr[0] == "PING" {
					reply(c, "PONG", Simple)
				} else if strings.ToLower(commandArr[0]) == "echo" {
					reply(c, commandArr[1], Bulk)
				} else if commandArr[0] == "SET" {
					if len(commandArr) != 3 && len(commandArr) != 5 {
						reply(c, "Need 2 parameters", Other)
					} else {
						key := commandArr[1]
						value := commandArr[2]

						// timer with arbitrary value, if no EX or PX key then no behavior set after channel fires
						_, found := m[key]
						if !(found) {
							newValue := Value{value, time.NewTimer(1 * time.Second)}
							m[key] = &newValue
						} else {
							v := m[key]
							v.val = value
						}

						if len(commandArr) == 5 {
							timeLabel := strings.ToUpper(commandArr[3])
							timeAmount, err := strconv.Atoi(commandArr[4])
							if err != nil {
								reply(c, "Error parsing time value", Other)
							}

							if timeLabel == "EX" {
								// seconds
								timeAmount *= 1000
							} else if timeLabel != "PX" {
								// other case
								reply(c, "Error parsing time label", Other)
							}

							go func() {

								stop := m[key].timer.Stop()

								if stop {
									fmt.Printf("Existing timer for Key %s stopped.\n", key)
								}

								value := m[key]

								value.timer = time.NewTimer(time.Duration(timeAmount) * time.Millisecond)

								<-value.timer.C
								fmt.Printf("Existing key %s deleted.\n", key)
								delete(m, key)
							}()

						}

						reply(c, "OK", Simple)
					}
				} else if commandArr[0] == "GET" {
					if len(commandArr) != 2 {
						reply(c, "Need 1 parameter", Other)
					}
					key := commandArr[1]

					value, ok := m[key]
					if ok == false {
						reply(c, "", Null)
					} else {
						reply(c, value.val, Bulk)
					}
				} else {
					reply(c, "Excluded", Other)
				}
			}

		}(conn)
	}
}
