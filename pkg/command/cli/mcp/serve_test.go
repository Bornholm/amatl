package mcp

import (
	"context"
	"testing"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

// TestServerReportsVersion checks that the server announces the version it
// was given, and not a fixed one
func TestServerReportsVersion(t *testing.T) {
	srv := newTestServer(t, "doc.md", "# Title\n")

	server := newServer(srv, "1.2.3-test")

	serverTransport, clientTransport := sdkmcp.NewInMemoryTransports()

	ctx := context.Background()

	serverSession, err := server.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatalf("%+v", err)
	}
	defer serverSession.Close()

	client := sdkmcp.NewClient(&sdkmcp.Implementation{Name: "test", Version: "0"}, nil)

	clientSession, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("%+v", err)
	}
	defer clientSession.Close()

	info := clientSession.InitializeResult().ServerInfo
	if info == nil {
		t.Fatal("expected the server to describe itself")
	}

	if e, g := "1.2.3-test", info.Version; e != g {
		t.Errorf("version: expected %q, got %q", e, g)
	}

	if e, g := "amatl", info.Name; e != g {
		t.Errorf("name: expected %q, got %q", e, g)
	}
}
