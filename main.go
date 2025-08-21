package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"mcp-context7/internal/context7"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

const (
	defaultTransport  = "stdio"
	allowedTransports = "stdio,http,sse"
	serverName        = "Context7"
	serverVersion     = "1.0.13"
)

func main() {
	// CLI flags
	transport := flag.String("transport", defaultTransport, "transport type: stdio, http, sse")
	// port := flag.Int("port", defaultPort, "port for HTTP/SSE transport") // removed, not needed
	flag.Parse()

	// Validate transport
	if *transport != "stdio" && *transport != "http" && *transport != "sse" {
		fmt.Fprintf(os.Stderr, "Invalid --transport value: '%s'. Must be one of: %s.\n", *transport, allowedTransports)
		os.Exit(1)
	}

	// Create MCP server
	s := server.NewMCPServer(
		"mcp-context7",
		"1.0.13",
		server.WithToolCapabilities(true),
	)

	// Add tools and handlers
	s.AddTool(
		context7.Tools()[0],
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			libraryName := req.GetString("libraryName", "")
			resp, err := context7.SearchLibraries(ctx, libraryName)
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			return mcp.NewToolResultText(context7.FormatSearchResults(resp)), nil
		},
	)
	s.AddTool(
		context7.Tools()[1],
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			libID := req.GetString("context7CompatibleLibraryID", "")
			topic := req.GetString("topic", "")
			tokens := req.GetInt("tokens", context7.DefaultMinTokens)
			doc, err := context7.FetchLibraryDocumentation(ctx, libID, tokens, topic)
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			return mcp.NewToolResultText(doc), nil
		},
	)

	// Only run stdio server
	if err := server.ServeStdio(s); err != nil {
		fmt.Fprintf(os.Stderr, "Fatal error running stdio server: %v\n", err)
		os.Exit(1)
	}
}
