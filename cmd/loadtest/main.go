package main

import (
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/Mamsheikh/tcp-chat/internal/protocol"
)

func main() {
	var wg sync.WaitGroup
	numClients := 1000

	for i := 0; i < numClients; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			conn, err := net.Dial("tcp", ":8080")
			if err != nil {
				panic(err)
			}
			defer conn.Close()

			msg := protocol.Message{
				Type:    protocol.TypeJoin,
				Room:    "test",
				Payload: "",
			}
			conn.Write(msg.Encode())

			for range 3 {
				msg := protocol.Message{
					Type:    protocol.TypeMsg,
					Room:    "test",
					Payload: fmt.Sprintf("test-%d", i),
				}
				conn.Write(msg.Encode())
			}

			leaveMsg := protocol.Message{
				Type:    protocol.TypeLeave,
				Room:    "test",
				Payload: "",
			}

			conn.Write(leaveMsg.Encode())
			time.Sleep(100 * time.Millisecond)
		}(i)
	}

	wg.Wait()
	fmt.Println("Load test complete")
}
