// Command mcpserver is a real MCP server, built on the official Go SDK, that serves the order list of
// examples/mcpapp as an MCP App: resources/read for ui://orders/list, tools/list with the _meta.ui link,
// tools/call with text for the model and the table as HTML in _meta.
//
//	go run . [-static dir] [-http addr]
//
// Without -http it speaks MCP over stdio (what Claude Desktop starts); with it, streamable HTTP at
// /mcp. -static names the folder cmd/static wrote and makes the resource self-contained.
package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	orders "github.com/mind-vm/tabler-templ/examples/mcpapp"
	"github.com/mind-vm/tabler-templ/mcpapp"
)

func main() {
	static := flag.String("static", "", "inline Tabler into the resource from this folder (made by cmd/static) instead of linking jsDelivr")
	addr := flag.String("http", "", "serve streamable HTTP on this address (e.g. 0.0.0.0:8090) instead of stdio")
	flag.Parse()
	// stdout is the protocol on stdio: log to stderr only
	log.SetOutput(os.Stderr)
	if *static != "" {
		mcpapp.UseBundle(os.DirFS(*static))
	}
	server := newServer(orders.New(orders.NewStore()))

	if *addr != "" {
		log.Printf("MCP on http://%s/mcp", *addr)
		log.Fatal(http.ListenAndServe(*addr, httpHandler(server)))
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := server.Run(ctx, &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}

// httpHandler serves server as streamable HTTP at /mcp.
func httpHandler(server *mcp.Server) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/mcp", mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server }, nil))
	return mux
}
