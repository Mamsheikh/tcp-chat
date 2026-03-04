package main

import (
	"encoding/binary"
	"fmt"
)

const (
	TypeJoin = 0x01
	TypeMsg  = 0x02
)

type Message struct {
	Type    uint8
	Room    string
	Payload string
}

func (m *Message) Encode() []byte {
	roomBytes := []byte(m.Room)
	payloadBytes := []byte(m.Payload)

	totalLen := 4 + len(roomBytes) + len(payloadBytes)
	pkt := make([]byte, totalLen)

	pkt[0] = m.Type
	pkt[1] = uint8(len(roomBytes))
	binary.BigEndian.PutUint16(pkt[2:4], uint16(len(payloadBytes)))

	copy(pkt[4:], roomBytes)
	copy(pkt[4+len(roomBytes):], payloadBytes)

	return pkt
}

func Decode(data []byte) (*Message, error) {
	fmt.Println("---- DECODING START ----")
	fmt.Printf("Raw bytes received: %v\n", data)

	if len(data) < 4 {
		return nil, fmt.Errorf("packet too short")
	}

	msgType := data[0]
	roomLen := int(data[1])
	payloadLen := int(binary.BigEndian.Uint16(data[2:4]))

	fmt.Printf("Header parsed:\n")
	fmt.Printf("  Type: %d\n", msgType)
	fmt.Printf("  Room Length: %d\n", roomLen)
	fmt.Printf("  Payload Length: %d\n", payloadLen)

	expectedLen := 4 + roomLen + payloadLen
	if len(data) < expectedLen {
		return nil, fmt.Errorf("incomplete packet")
	}

	room := string(data[4 : 4+roomLen])
	payload := string(data[4+roomLen : expectedLen])

	fmt.Printf("Extracted Room: %s\n", room)
	fmt.Printf("Extracted Payload: %s\n", payload)
	fmt.Println("---- DECODING END ----")

	return &Message{
		Type:    msgType,
		Room:    room,
		Payload: payload,
	}, nil
}

func main() {
	// Simulate client
	clientMsg := &Message{
		Type:    TypeMsg,
		Room:    "general",
		Payload: "hello everyone",
	}

	fmt.Println("==== CLIENT SIDE ====")
	fmt.Printf("Original struct: %+v\n", clientMsg)

	encoded := clientMsg.Encode()

	fmt.Printf("Encoded bytes: %v\n", encoded)
	fmt.Println()

	// Simulate server receiving bytes
	fmt.Println("==== SERVER SIDE ====")
	decoded, err := Decode(encoded)
	if err != nil {
		panic(err)
	}

	fmt.Printf("\nReconstructed struct: %+v\n", decoded)
}
