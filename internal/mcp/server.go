package mcp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/Mscotello/forge/internal/feature"
)

// Server implements an MCP server over stdio.
type Server struct {
	db      *feature.DB
	tools   []Tool
	reader  *bufio.Reader
	writer  io.Writer
	version string
}

// NewServer creates a new MCP server.
func NewServer(db *feature.DB, version string) *Server {
	s := &Server{
		db:      db,
		version: version,
		reader:  bufio.NewReader(os.Stdin),
		writer:  os.Stdout,
	}
	s.tools = s.defineTools()
	return s
}

// Run starts the server and processes requests until EOF.
func (s *Server) Run() error {
	for {
		line, err := s.reader.ReadBytes('\n')
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("reading request: %w", err)
		}

		var req Request
		if err := json.Unmarshal(line, &req); err != nil {
			s.sendError(nil, ParseError, "Parse error", err.Error())
			continue
		}

		s.handleRequest(&req)
	}
}

func (s *Server) handleRequest(req *Request) {
	switch req.Method {
	case "initialize":
		s.handleInitialize(req)
	case "initialized":
		// Client notification, no response needed
	case "tools/list":
		s.handleListTools(req)
	case "tools/call":
		s.handleCallTool(req)
	default:
		s.sendError(req.ID, MethodNotFound, "Method not found", req.Method)
	}
}

func (s *Server) handleInitialize(req *Request) {
	result := InitializeResult{
		ProtocolVersion: "2024-11-05",
		Capabilities: ServerCapability{
			Tools: &ToolsCapability{},
		},
		ServerInfo: ServerInfo{
			Name:    "forge-feature",
			Version: s.version,
		},
	}
	s.sendResult(req.ID, result)
}

func (s *Server) handleListTools(req *Request) {
	result := ListToolsResult{Tools: s.tools}
	s.sendResult(req.ID, result)
}

func (s *Server) handleCallTool(req *Request) {
	var params CallToolParams
	if err := json.Unmarshal(req.Params, &params); err != nil {
		s.sendError(req.ID, InvalidParams, "Invalid params", err.Error())
		return
	}

	result, err := s.callTool(params.Name, params.Arguments)
	if err != nil {
		s.sendResult(req.ID, CallToolResult{
			Content: []ContentBlock{TextContent(err.Error())},
			IsError: true,
		})
		return
	}

	s.sendResult(req.ID, result)
}

func (s *Server) sendResult(id json.RawMessage, result any) {
	resp := Response{
		JSONRPC: "2.0",
		ID:      id,
		Result:  result,
	}
	s.send(resp)
}

func (s *Server) sendError(id json.RawMessage, code int, message, data string) {
	resp := Response{
		JSONRPC: "2.0",
		ID:      id,
		Error: &Error{
			Code:    code,
			Message: message,
			Data:    data,
		},
	}
	s.send(resp)
}

func (s *Server) send(resp Response) {
	data, _ := json.Marshal(resp)
	fmt.Fprintf(s.writer, "%s\n", data)
}
