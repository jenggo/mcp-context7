package context7

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/goccy/go-json"

	"github.com/mark3labs/mcp-go/mcp"
)

// SearchResult represents a single library search result.
type SearchResult struct {
	ID            string   `json:"id"`
	Title         string   `json:"title"`
	Description   string   `json:"description"`
	Branch        string   `json:"branch"`
	LastUpdate    string   `json:"lastUpdateDate"`
	State         string   `json:"state"`
	TotalTokens   int      `json:"totalTokens"`
	TotalSnippets int      `json:"totalSnippets"`
	TotalPages    int      `json:"totalPages"`
	Stars         int      `json:"stars,omitempty"`
	TrustScore    float64  `json:"trustScore,omitempty"`
	Versions      []string `json:"versions,omitempty"`
}

// SearchResponse represents the response from the search API.
type SearchResponse struct {
	Error   string         `json:"error,omitempty"`
	Results []SearchResult `json:"results"`
}

const (
	context7APIBaseURL = "https://context7.com/api"
	defaultType        = "txt"
	DefaultMinTokens   = 10000
)

// Tools returns a slice of MCP tools for Context7 functionality (schemas only, no handlers).
func Tools() []mcp.Tool {
	return []mcp.Tool{
		mcp.NewTool(
			"resolve-library-id",
			mcp.WithDescription(`Resolves a package/product name to a Context7-compatible library ID and returns a list of matching libraries.

You MUST call this function before 'get-library-docs' to obtain a valid Context7-compatible library ID UNLESS the user explicitly provides a library ID in the format '/org/project' or '/org/project/version' in their query.

Selection Process:
1. Analyze the query to understand what library/package the user is looking for
2. Return the most relevant match based on:
- Name similarity to the query (exact matches prioritized)
- Description relevance to the query's intent
- Documentation coverage (prioritize libraries with higher Code Snippet counts)
- Trust score (consider libraries with scores of 7-10 more authoritative)

Response Format:
- Return the selected library ID in a clearly marked section
- Provide a brief explanation for why this library was chosen
- If multiple good matches exist, acknowledge this but proceed with the most relevant one
- If no good matches exist, clearly state this and suggest query refinements

For ambiguous queries, request clarification before proceeding with a best-guess match.`),
			mcp.WithString("libraryName", mcp.Description("Library name to search for and retrieve a Context7-compatible library ID.")),
		),
		mcp.NewTool(
			"get-library-docs",
			mcp.WithDescription("Fetches up-to-date documentation for a library. You must call 'resolve-library-id' first to obtain the exact Context7-compatible library ID required to use this tool, UNLESS the user explicitly provides a library ID in the format '/org/project' or '/org/project/version' in their query."),
			mcp.WithString("context7CompatibleLibraryID", mcp.Description("Exact Context7-compatible library ID (e.g., '/mongodb/docs', '/vercel/next.js', '/supabase/supabase', '/vercel/next.js/v14.3.0-canary.87') retrieved from 'resolve-library-id' or directly from user query in the format '/org/project' or '/org/project/version'.")),
			mcp.WithString("topic", mcp.Description("Topic to focus documentation on (e.g., 'hooks', 'routing').")),
			mcp.WithNumber("tokens", mcp.Description(fmt.Sprintf("Maximum number of tokens of documentation to retrieve (default: %d). Higher values provide more context but consume more tokens.", DefaultMinTokens))),
		),
	}
}

// searchLibraries queries the Context7 API for libraries matching the query.
func SearchLibraries(ctx context.Context, query string) (*SearchResponse, error) {
	apiURL := fmt.Sprintf("%s/v1/search?query=%s", context7APIBaseURL, url.QueryEscape(query))
	req, err := http.NewRequestWithContext(ctx, "GET", apiURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return &SearchResponse{Error: fmt.Sprintf("Failed to search libraries. Error code: %d", resp.StatusCode)}, nil
	}
	var result SearchResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// fetchLibraryDocumentation fetches documentation for a specific library.
func FetchLibraryDocumentation(ctx context.Context, libraryID string, tokens int, topic string) (string, error) {
	libID := strings.TrimPrefix(libraryID, "/")
	url := fmt.Sprintf("%s/v1/%s?type=%s&tokens=%d", context7APIBaseURL, libID, defaultType, tokens)
	if topic != "" {
		url += "&topic=" + topic
	}
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("X-Context7-Source", "mcp-server")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to fetch documentation. error code: %d", resp.StatusCode)
	}
	text := string(body)
	if text == "" || text == "No content available" || text == "No context data available" {
		return "", fmt.Errorf("documentation not found or not finalized for this library. this might have happened because you used an invalid Context7-compatible library ID. to get a valid Context7-compatible library ID, use the 'resolve-library-id' with the package name you wish to retrieve documentation for")
	}
	return text, nil
}

// formatSearchResult formats a single search result.
func FormatSearchResult(result SearchResult) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("- Title: %s\n", result.Title))
	b.WriteString(fmt.Sprintf("- Context7-compatible library ID: %s\n", result.ID))
	b.WriteString(fmt.Sprintf("- Description: %s\n", result.Description))
	if result.TotalSnippets != -1 {
		b.WriteString(fmt.Sprintf("- Code Snippets: %d\n", result.TotalSnippets))
	}
	if result.TrustScore != -1 {
		b.WriteString(fmt.Sprintf("- Trust Score: %.1f\n", result.TrustScore))
	}
	if len(result.Versions) > 0 {
		b.WriteString(fmt.Sprintf("- Versions: %s\n", strings.Join(result.Versions, ", ")))
	}
	return b.String()
}

// formatSearchResults formats a search response.
func FormatSearchResults(resp *SearchResponse) string {
	if resp == nil || len(resp.Results) == 0 {
		if resp != nil && resp.Error != "" {
			return resp.Error
		}
		return "No documentation libraries found matching your query."
	}
	results := make([]string, 0, len(resp.Results))
	for _, r := range resp.Results {
		results = append(results, FormatSearchResult(r))
	}
	return strings.Join(results, "\n----------\n")
}
