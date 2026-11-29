package main

import "testing"

func TestInboxPeekAckDoesNotDrop(t *testing.T) {
	a := &App{}
	a.pushInbox([]inboxItem{
		{Kind: "url", Value: "https://a.example/file.zip", Source: "clipboard", AddedAt: 1},
		{Kind: "url", Value: "magnet:?xt=urn:btih:abc", Source: "protocol", AddedAt: 2},
	})
	peeked := a.peekInbox()
	if len(peeked) != 2 {
		t.Fatalf("peek %d", len(peeked))
	}
	if n := len(a.peekInbox()); n != 2 {
		t.Fatalf("peek must not consume, got %d", n)
	}
	if n := a.ackInbox([]inboxItem{peeked[0]}); n != 1 {
		t.Fatalf("ack n=%d", n)
	}
	left := a.peekInbox()
	if len(left) != 1 || left[0].Value != "magnet:?xt=urn:btih:abc" {
		t.Fatalf("left=%+v", left)
	}
}
