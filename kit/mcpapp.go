package kit

// MCPAppTexts are the texts of package mcpapp's own UI (the bridge in an MCP Apps view). Group
// Messages.MCPApp.
type MCPAppTexts struct {
	// Error is the heading of the alert a failed tool call shows when the error has no text of its own.
	Error string
}

var (
	mcpappEnglish = MCPAppTexts{Error: "Error"}
	mcpappGerman  = MCPAppTexts{Error: "Fehler"}
)
