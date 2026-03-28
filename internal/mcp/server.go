// Package mcp implements the MCP server and client dispatch for Aviary.
package mcp

import (
	"bytes"
	"io"
	"net"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/lsegal/aviary/internal/agent"
	"github.com/lsegal/aviary/internal/buildinfo"
)

// isLoopback returns true if the remote address is a loopback address.
func isLoopback(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		host = addr
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// NewServer creates and configures an MCP server with all Aviary tools registered.
func NewServer() *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{
		Name:    "aviary",
		Version: buildinfo.Version,
	}, nil)

	Register(s)

	return s
}

// HTTPHandler returns an http.Handler for the MCP server using the
// Streamable HTTP transport (MCP spec compliant).
func HTTPHandler(s *mcp.Server) http.Handler {
	base := mcp.NewStreamableHTTPHandler(func(_ *http.Request) *mcp.Server {
		return s
	}, nil)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Only trust X-Aviary-Agent-ID from loopback requests to prevent spoofing.
		if agentID := r.Header.Get("X-Aviary-Agent-ID"); agentID != "" {
			if isLoopback(r.RemoteAddr) {
				r = r.WithContext(agent.WithSessionAgentID(r.Context(), agentID))
			}
		}
		if r.Method == http.MethodPost && r.Body != nil {
			body, err := io.ReadAll(r.Body)
			if err == nil {
				r.Body = io.NopCloser(bytes.NewReader(body))
				if name, args, ok := extractToolCallFromPayload(body); ok {
					logToolCall("http", name, args)
				}
			}
		}
		base.ServeHTTP(w, r)
	})
}
