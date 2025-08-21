# MCP Context7

**mcp-context7** is a Go-based MCP (Model Context Protocol) server that brings the power of Context7’s documentation and library search to agentic workflows, automation, and developer tools.

---

## What is MCP Context7?

MCP Context7 acts as a bridge between the Context7 documentation platform and any MCP-compatible agent, CLI, or automation system. It exposes Context7’s advanced library/documentation search and retrieval capabilities as MCP tools, making it easy for agents and developers to programmatically resolve library IDs and fetch up-to-date documentation.

Whether you’re building autonomous agents, integrating with Zed, or just want a smarter way to access structured documentation, MCP Context7 is designed for you.

---

## Features

- **Library Search**: Find libraries/packages by name and get Context7-compatible library IDs, complete with metadata and trust scores.
- **Documentation Retrieval**: Fetch documentation, code snippets, and Q&A for any supported library, with topic and token filtering.
- **Agentic Ready**: Designed for autonomous agents, workflows, and integrations.
- **Modern Go**: Uses the latest MCP Go library and follows best practices.
- **Fast & Reliable**: Optimized for speed and robust error handling.

---

## Provided Tools

- `resolve-library-id`: Search for libraries/packages by name and get Context7-compatible library IDs.
- `get-library-docs`: Fetch documentation, code snippets, and Q&A for any supported library, with optional topic and token filtering.

---

## Why Use MCP Context7?

- Automate documentation lookup and retrieval in your tools, bots, or workflows.
- Integrate with Zed, CLI, or any MCP-compatible platform.
- Get structured, up-to-date docs for thousands of libraries, frameworks, and APIs.
- Power your agentic systems with reliable, context-rich knowledge.

---

## Quick Start

1. **Build and run the server:**
   ```bash
   go build -o main .
   ./main
   ```

2. **Use MCP tools to interact:**
   ```bash
   mcptools call resolve-library-id --params '{"libraryName":"react"}' ./main
   mcptools call get-library-docs --params '{"context7CompatibleLibraryID":"/reactjs/react.dev","tokens":1000}' ./main
   ```

---

## Example Use Cases

- **Agentic Automation**: Let your bots and agents fetch documentation and code examples on demand.
- **Developer Productivity**: Integrate with your editor or CLI for instant library lookup and docs.
- **Knowledge Management**: Build smarter workflows that leverage Context7’s structured documentation.

---

## Summary

**mcp-context7** is your gateway to Context7’s documentation universe—agentic, automated, and always up-to-date. Perfect for developers, agents, and platforms that need structured, reliable knowledge at their fingertips.

---