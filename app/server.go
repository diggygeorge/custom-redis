package main

import (
	"flag"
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
	Array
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
		c.Write([]byte("$" + strconv.Itoa(len(resp)) + "\r\n" + resp + "\r\n"))
	case Simple:
		c.Write([]byte("+" + resp + "\r\n"))
	case Null:
		c.Write([]byte("$-1\r\n"))
	case Array:
		respArr := strings.Split(resp, "\r\n")
		str := "*"
		str += strconv.Itoa(len(respArr)-1) + "\r\n"

		for i := 0; i < len(respArr)-1; i++ {
			str += "$" + strconv.Itoa(len(respArr[i])) + "\r\n" + respArr[i] + "\r\n"
		}

		c.Write([]byte(str))
	case Other:
		c.Write([]byte(resp + "\r\n"))
	}
}

func main() {

	l, err := net.Listen("tcp", ":6379")
	if err != nil {
		fmt.Println("Failed to bind to port 6379: ", err.Error())
		os.Exit(1)
	}

	config := make(map[string]string)

	// handle external flags
	dir := flag.String("dir", "", "Working directory for persistence files")
	dbfilename := flag.String("dbfilename", "", "RDB snapshot filename")
	flag.Parse()

	config["dir"] = *dir
	config["dbfilename"] = *dbfilename

	dict := make(map[string]*Value)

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
					reply(c, "Unknown", Other)
					continue
				}
				commandLen := len(commandArr)
				fmt.Println(commandArr)
				fmt.Printf("Length: %d\n", commandLen)
				if commandArr[0] == "q" {
					reply(c, "q", Other)
				} else if commandArr[0] == "PING" {
					reply(c, "PONG", Simple)
				} else if strings.ToLower(commandArr[0]) == "echo" {
					reply(c, commandArr[1], Bulk)
				} else if commandArr[0] == "SET" {
					if commandLen != 3 && commandLen != 5 {
						reply(c, "Need 2 parameters", Other)
					} else {
						key := commandArr[1]
						value := commandArr[2]

						// timer with arbitrary value, if no EX or PX key then no behavior set after channel fires
						_, found := dict[key]
						if !(found) {
							newValue := Value{value, time.NewTimer(1 * time.Second)}
							dict[key] = &newValue
						} else {
							v := dict[key]
							v.val = value
						}

						if commandLen == 5 {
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

								stop := dict[key].timer.Stop()

								if stop {
									fmt.Printf("Existing timer for Key %s stopped.\n", key)
								}

								value := dict[key]

								value.timer = time.NewTimer(time.Duration(timeAmount) * time.Millisecond)

								<-value.timer.C
								fmt.Printf("Existing key %s deleted.\n", key)
								delete(dict, key)
							}()

						}

						reply(c, "OK", Simple)
					}
				} else if commandArr[0] == "GET" {
					if commandLen != 2 {
						reply(c, "Need 1 parameter", Other)
					}
					key := commandArr[1]

					value, ok := dict[key]
					if ok == false {
						reply(c, "", Null)
					} else {
						reply(c, value.val, Bulk)
					}
				} else if commandArr[0] == "CONFIG" {
					if commandLen < 3 {
						reply(c, "Need more parameters", Other)
					} else {
						if commandArr[1] == "GET" {
							resp := ""
							for i := 2; i < commandLen; i++ {
								key := commandArr[i]
								value := config[key]
								resp += key + "\r\n" + value + "\r\n"
							}
							fmt.Println(config)
							fmt.Println("config get response: " + resp)
							reply(c, resp, Array)

						} else if commandArr[1] == "SET" {
							for i := 2; i < commandLen; i += 2 {
								if i+1 == commandLen {
									reply(c, "Parameter missing value", Other)
								}
								config[commandArr[i]] = commandArr[i+1]
							}
							fmt.Println(config)
							reply(c, "OK", Simple)
						} else {
							reply(c, "Need GET or SET as first parameter", Other)
						}
					}
				} else {
					reply(c, "Excluded", Other)
				}
			}

		}(conn)
	}
}
