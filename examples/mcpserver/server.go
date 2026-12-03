package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	orders "github.com/mind-vm/tabler-templ/examples/mcpapp"
	"github.com/mind-vm/tabler-templ/mcpapp"
)

// newServer is the MCP server of the order list: examples/mcpapp's tools and resource behind the SDK.
//
// The SDK's tool, resource and result types all embed mcp.Meta (a map[string]any, "_meta" on the wire),
// so what package mcpapp builds (ToolMeta, ResourceMeta.Meta, ResultMeta) is assigned as it is. The tools
// go in with the low-level Server.AddTool: their input schemas come from the demo and the handler is
// handed the raw arguments and the request's _meta, which carries the host's language.
func newServer(app *orders.App) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "tabler-templ-orders", Version: "1.0.0"}, nil)

	for _, r := range []struct{ uri, name, title, description string }{
		{orders.ResourceURI, "orders", "Orders", "The order list as an MCP App."},
		{orders.ChartResourceURI, "order-insights", "Order insights", "Assistant result blocks and charts as an MCP App."},
	} {
		s.AddResource(&mcp.Resource{
			URI:         r.uri,
			Name:        r.name,
			Title:       r.title,
			Description: r.description,
			MIMEType:    mcpapp.MIMEType,
		}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
			uri := req.Params.URI
			res, err := app.Resource(ctx, uri)
			if err != nil {
				return nil, mcp.ResourceNotFoundError(uri)
			}
			return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{{
				URI:      uri,
				MIMEType: mcpapp.MIMEType,
				Text:     res["text"].(string),
				Meta:     res["_meta"].(map[string]any),
			}}}, nil
		})
	}

	for _, t := range app.Tools() {
		s.AddTool(&mcp.Tool{
			Name:        t.Name,
			Description: t.Description,
			InputSchema: t.InputSchema,
			Meta:        t.Meta,
		}, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			var args map[string]any
			if len(req.Params.Arguments) > 0 {
				if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
					return nil, fmt.Errorf("arguments: %w", err)
				}
			}
			r := app.Call(ctx, req.Params.Name, args, req.Params.Meta)
			out := &mcp.CallToolResult{IsError: r.IsError, Meta: r.Meta}
			for _, c := range r.Content {
				out.Content = append(out.Content, &mcp.TextContent{Text: c.Text})
			}
			return out, nil
		})
	}
	return s
}
