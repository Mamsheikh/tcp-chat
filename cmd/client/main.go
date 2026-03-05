package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"

	"github.com/Mamsheikh/tcp-chat/internal/protocol"
)

func main() {
	conn, err := net.Dial("tcp", ":8080")
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	msg := protocol.Message{
		Type:    protocol.TypeJoin,
		Room:    "test",
		Payload: "Testing! Testing!! Testing!!!",
	}

	conn.Write(msg.Encode())

	go func() {
		buf := make([]byte, 1024)
		for {
			n, err := conn.Read(buf)
			if err != nil {
				return
			}
			decoded, _ := protocol.Decode(buf[:n])
			fmt.Printf("[%s] %s\n", decoded.Room, decoded.Payload)
		}
	}()

	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Println("> ")
		input, _ := reader.ReadString('\n')
		text := strings.TrimSpace(input)

		if text == "/quit" {
			exitMsg := protocol.Message{
				Type:    protocol.TypeLeave,
				Room:    "test",
				Payload: "",
			}
			conn.Write(exitMsg.Encode())
			conn.Close()
			break
		}

		newMsg := protocol.Message{
			Type:    protocol.TypeMsg,
			Room:    "test",
			Payload: text,
		}
		conn.Write(newMsg.Encode())
	}

}
