package protocol

import (
	"bytes"
	"testing"
)

func TestFilePacket_RoundTrip(t *testing.T) {
	packet := &Message{
		Type:    TypeJoin,
		Room:    "general",
		Payload: "How are you doing?",
	}

	encoded := packet.Encode()
	decoded, err := Decode(encoded)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if packet.Type != decoded.Type ||
		packet.Room != decoded.Room ||
		!bytes.Equal([]byte(packet.Payload), []byte(decoded.Payload)) {
		t.Errorf("mismatch after decode")
	}
}

func TestMessage_EmptyFields(t *testing.T) {
	tests := []Message{
		{
			Type:    TypeJoin,
			Room:    "",
			Payload: "",
		},
		{
			Type:    TypeMsg,
			Room:    "general",
			Payload: "",
		},
		{
			Type:    TypeLeave,
			Room:    "",
			Payload: "bye",
		},
	}

	for _, msg := range tests {
		encoded := msg.Encode()

		decoded, err := Decode(encoded)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if msg.Type != decoded.Type ||
			msg.Room != decoded.Room ||
			msg.Payload != decoded.Payload {
			t.Errorf("expected %+v got %+v", msg, decoded)
		}
	}
}

func TestDecode_ShortPacket(t *testing.T) {
	shortPackets := [][]byte{
		{},
		{1},
		{1, 2},
		{1, 2, 3},
	}

	for _, data := range shortPackets {
		_, err := Decode(data)
		if err == nil {
			t.Errorf("expected error for short packet: %v", data)
		}
	}
}
