package acp

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"testing"
	"time"
)

// TestListMessagesWireRoundtrip drives a real JSON-RPC session/list_messages
// request through RunTransport and checks the response reaches the client
// (dispatch by method name + response serialization).
func TestListMessagesWireRoundtrip(t *testing.T) {
	srv := NewServer("wire-test", "1.0.0", &floodHandler{})
	stdinR, stdinW := io.Pipe()
	stdoutR, stdoutW := io.Pipe()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	runDone := make(chan struct{})
	go func() {
		defer close(runDone)
		_ = srv.RunTransport(ctx, stdoutW, stdinR)
	}()
	t.Cleanup(func() {
		cancel()
		_ = stdinW.Close()
		_ = stdoutW.Close()
		<-runDone
	})

	go func() {
		defer stdinW.Close()
		req := `{"jsonrpc":"2.0","id":"1","method":"session/list_messages","params":{"sessionId":"s1","limit":5}}` + "\n"
		testWriteString(stdinW, req)
	}()

	var got map[string]any
	sc := bufio.NewScanner(stdoutR)
	for sc.Scan() {
		var m map[string]any
		if err := json.Unmarshal(sc.Bytes(), &m); err == nil {
			if idVal, ok := m["id"]; ok && idVal != nil {
				got = m
				break
			}
		}
	}
	if got == nil {
		t.Fatal("no response received")
	}
	if errVal, ok := got["error"]; ok && errVal != nil {
		t.Fatalf("unexpected error: %v", errVal)
	}
	resRaw := testMapValue(t, got, "result")
	res, ok := resRaw.(map[string]any)
	if !ok {
		t.Fatalf("result = %#v", resRaw)
	}
	msgsRaw, msgsOK := res["messages"]
	msgs, ok := msgsRaw.([]any)
	if msgsOK && ok && len(msgs) != 0 {
		t.Errorf("messages = %v, want empty list", msgs)
	}
}
