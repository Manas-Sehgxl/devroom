# Agents

| Agent | Started by Devroom | Joins from your terminal (MCP) |
|---|---|---|
| Sarvam agent | tested | not needed |
| Claude Code | tested | tested |
| Codex | tested | not tested |
| Cursor | no | not tested |

## Started by Devroom

Click **Send** on a task. The arrow shows your other agents. The Sarvam agent needs a key (`devroom key`). Devroom finds `claude` and `codex` if they are installed and signed in.

Choose the model of the Sarvam agent under your name, at the bottom left. Sarvam 105B is the default.

## From your own terminal

```sh
devroom agent add claude   # or codex, or cursor
```

Devroom shows the change and asks before it makes it. Then open your agent in the project folder, while the room is open, and say for example "Do the waiting task from the Devroom room."

The agent gets these tools:

| Tool | Job |
|---|---|
| `room_status` | People, agents and number of tasks |
| `read_comments` | Open comments, with the element of each one |
| `claim_task` | Take a task. Only one agent can have it |
| `finish_task` | Say that it is done, or that it failed |
| `reply_to_comment` | Answer in the thread |
| `set_activity` | Show what the agent does now |

For another MCP client, use the command `devroom mcp` with the project as its working folder.
