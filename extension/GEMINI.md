# Generic Data Extension

You have access to a persistent key-value data store via the `generic-data` MCP server.

## Available Tools

- **`save_data`** — Save any piece of information with a scope and target_id.
- **`query_data`** — Search stored data by keyword, optionally filtered by scope/target_id.
- **`get_all_data`** — Retrieve all entries for a specific scope and target_id.
- **`delete_data`** — Delete all entries for a specific scope and target_id.

## Scopes

| Scope | target_id | Use for |
|-------|-----------|---------|
| `task` | ticket/issue ID (e.g. `TICKET-42`) | Debugging logs, trial-and-error notes |
| `project` | repo/project name (e.g. `my-app`) | Architecture decisions, coding rules |
| `global` | *(empty string)* | Universal preferences across all projects |

## Behavior Guidelines

- When starting work on a project or task, call `query_data` to check for relevant stored context.
- When you solve a complex problem, call `save_data` to record the solution for future sessions.
- When citing stored data, state: *"Based on stored context for this project..."*
