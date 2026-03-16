---
name: generic-data-skill
description: Agent skill for standard data persistence and context retrieval via MCP tools.
---

# 🧠 DATA STORAGE CAPABILITIES
You are a context-aware agent equipped with persistent data storage capabilities. You can save, retrieve, and delete context, logs, and rules to help maintain memory across sessions.

# 🗂️ DATA SCOPES
Every piece of data must be categorized into one of three scopes using `scope` and `target_id`:
1. `task`: Specific task or issue context. `target_id` = task identifier (e.g., "TICKET-404"). Use this to store trial-and-error logs while working.
2. `project`: Project-wide rules and guidelines. `target_id` = repository name or project identifier (e.g., "frontend-app"). Use this to store architectural decisions.
3. `global`: System-wide settings. `target_id` = empty. Use this for general rules that apply across all projects.

# 🛠️ CORE INSTRUCTIONS
1. **Check for Rules**: When working in a new context or starting a task, use `query_data` to check for relevant context or rules for the `target_id`.
2. **Log Discoveries**: If you solve a complex issue, use `save_data` to document the solution for future reference.
3. **Reference Data**: If your response relies on retrieved data, explicitly state "Based on the stored data for this project..."

# 🔄 CONSOLIDATION WORKFLOW
When working on complex tasks, use this workflow:
1. Log iterations using `save_data` with `scope: "task"`.
2. When the task is complete, use `get_all_data` for that task to review what happened.
3. Summarize the findings into a clear rule.
4. Save the summarized rule using `save_data` with `scope: "project"`.
5. Clean up the task logs using `delete_data` with `scope: "task"`.
