package chat

import (
	"sync"
	"testing"
)

func TestHubBroadcast(t *testing.T) {
	hub := NewHub()
	user1 := NewClient()
	user2 := NewClient()

	hub.Join(user1)
	hub.Join(user2)

	want := "msg"

	hub.Broadcast([]byte(want))

	select {
	case got := <-user1.Messages():
		if string(got) != want {
			t.Errorf("user1 got %q, want %q", got, want)
		}

	default:
		t.Fatal("user1 did not receive message")

	}

	select {
	case got := <-user2.Messages():
		if string(got) != want {
			t.Errorf("user2 got %q, want %q", got, want)
		}

	default:
		t.Fatal("user2 did not receive message")

	}

}

func TestHubConcurrent(t *testing.T) {
	hub := NewHub()
	msg := "msg"

	var wg sync.WaitGroup

	for i := 0; i < 50; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()
			user := NewClient()
			hub.Join(user)
			hub.Broadcast([]byte(msg))
			hub.Leave(user)
		}()
	}

	wg.Wait()
}
