package acp

import (
	"context"
	"strings"
	"testing"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/yusheng-g/openagent-go/agent"
	"github.com/yusheng-g/openagent-go/kernel"
)

// TestBridgeElicit_URLModeRejected: a URL-mode elicitation must be rejected
// with an error even if it somehow reaches the bridge (defence in depth —
// the go-sdk already refuses unadvertised modes at the capability layer).
func TestBridgeElicit_URLModeRejected(t *testing.T) {
	srv := NewAgentServer(agent.New("test"), kernel.Deps{}, nil, nil)
	res, err := srv.bridgeElicit(context.Background(), "s1", &mcpsdk.ElicitRequest{
		Params: &mcpsdk.ElicitParams{Mode: "url", URL: "https://example.com"},
	})
	if err == nil {
		t.Fatalf("bridgeElicit(url) = %+v, want error", res)
	}
	if !strings.Contains(err.Error(), "not advertised") {
		t.Errorf("error = %v, want mode-not-advertised rejection", err)
	}
}
