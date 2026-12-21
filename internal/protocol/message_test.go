package protocol

import (
	"errors"
	"strings"
	"testing"
)

func TestDecodeChat_Errors(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr error
	}{
		{name: "invalid json", input: `{bad`, wantErr: ErrInvalidJSON},
		{name: "empty text", input: `{"type":"chat","payload":{"text":"   "}}`, wantErr: ErrEmptyText},
		{name: "unknown type", input: `{"type":"ping","payload":{}}`, wantErr: ErrUnknownType},
		{name: "invalid payload", input: `{"type":"chat","payload":"oops"}`, wantErr: ErrInvalidJSON},
		{name: "text too long", input: `{"type":"chat","payload":{"text":"` + strings.Repeat("п", MaxTextLen+1) + `"}}`, wantErr: ErrTextTooLong},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := DecodeChat([]byte(tt.input))

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if got != (ChatPayload{}) {
				t.Errorf("got = %+v, want empty", got)
			}
		})
	}
}

func TestEncodeDecodeChat(t *testing.T) {
	data, err := Encode(TypeChat, ChatPayload{Text: "    привет    "})

	if err != nil {
		t.Fatalf("Encode error = %v", err)
	}

	got, err := DecodeChat(data)

	if err != nil {
		t.Fatalf("DecodeChat error = %v", err)
	}

	want := ChatPayload{Text: "привет"}

	if got != want {
		t.Errorf("got = %+v, want %+v", got, want)
	}
}
