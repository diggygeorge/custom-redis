package main

import (
	"fmt"
	"net"
	"os"
)

type Queue struct {
	Elements []int
	size     int
}

func (q *Queue) append(num int) {
	q.Elements = append(q.Elements, num)
	q.size++
}

func (q *Queue) pop() int {
	if len(q.Elements) > 0 {
		num := q.Elements[0]
		q.Elements = q.Elements[:1]
		q.size--
		return num
	}
	return -1
}

func (q *Queue) getSize() int {
	return q.size
}

func main() {
	conn, err := net.Dial("tcp", ":6379")

	if err != nil {
		fmt.Println("Client failed to connect to server: ", err.Error())
		os.Exit(1)
	}

	defer conn.Close()

	fmt.Println("Connection to port 6379 success!")
	queue := Queue{}
	var str string

	for {
		if queue.getSize() == 0 {
			fmt.Print("custom-redis> ")
		}
		// Note: Does multiple scans for multiple words
		fmt.Scan(&str)

		b := []byte(str)
		n, err := conn.Write(b)
		if err != nil {
			fmt.Println("Server is out!")
			break
		}
		//fmt.Printf("%d bytes written to port buffer!\n", n)
		if string(b) != "ECHO" {
			queue.append(n)
			read_b := make([]byte, 64)
			new, err := conn.Read(read_b)
			if err != nil {
				continue
			}
			//fmt.Printf("%d bytes read from port buffer: ", new)
			str := string(read_b[:new])
			if str == "quit" {
				break
			}
			fmt.Println(str)
			queue.pop()
		}
	}

}
