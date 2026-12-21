package protocol

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	TypeChat  = "chat"
	TypeError = "error"
)

type Envelope struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

type ChatPayload struct {
	Text string `json:"text"`
}

type ErrorPayload struct {
	Message string `json:"message"`
}

func Encode(msgType string, payload any) ([]byte, error) {
	raw, err := json.Marshal(payload)

	if err != nil {
		return nil, err
	}

	return json.Marshal(Envelope{
		Type:    msgType,
		Payload: raw,
	})
}

const MaxTextLen = 2000

var (
	ErrInvalidJSON = errors.New("bad json")
	ErrUnknownType = errors.New("unknown type")
	ErrEmptyText   = errors.New("text is empty")
	ErrTextTooLong = errors.New("text is too long")
)

func DecodeChat(data []byte) (ChatPayload, error) {
	var env Envelope

	if err := json.Unmarshal(data, &env); err != nil {
		return ChatPayload{}, fmt.Errorf("%w: %v", ErrInvalidJSON, err)
	}

	switch env.Type {
	case TypeChat:
		var p ChatPayload
		if err := json.Unmarshal(env.Payload, &p); err != nil {
			return ChatPayload{}, fmt.Errorf("%w: %v", ErrInvalidJSON, err)
		}

		p.Text = strings.TrimSpace(p.Text)

		if p.Text == "" {
			return ChatPayload{}, ErrEmptyText
		}

		if utf8.RuneCountInString(p.Text) > MaxTextLen {
			return ChatPayload{}, ErrTextTooLong
		}

		return p, nil

	default:
		return ChatPayload{}, ErrUnknownType

	}

}
