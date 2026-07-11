package natsembed

import (
	"testing"
	"time"

	"github.com/nats-io/nats.go"
)

func TestEmbed_PubSubRoundTrip_AC52(t *testing.T) {
	// AC-5.2
	srv, err := Start("127.0.0.1", 0)
	if err != nil {
		t.Fatalf("AC-5.2: Start: %v", err)
	}
	defer srv.Shutdown()

	url := srv.ClientURL()
	nc, err := nats.Connect(url)
	if err != nil {
		t.Fatalf("AC-5.2: connect: %v", err)
	}
	defer nc.Close()

	ch := make(chan []byte, 1)
	_, err = nc.Subscribe("test.subject", func(msg *nats.Msg) {
		ch <- msg.Data
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := nc.Flush(); err != nil {
		t.Fatal(err)
	}

	payload := []byte("hello-embed")
	if err := nc.Publish("test.subject", payload); err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-ch:
		if string(got) != string(payload) {
			t.Fatalf("AC-5.2: got %q", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("AC-5.2: timeout waiting for message")
	}
}
