# Architecture

Devroom is one Go program. Each person runs it on their own computer. We call the running program a *helper*.

```
 HOST                                                 TEAMMATE
 window (browser)                                     window (browser)
      |                                                    |
   helper  <==== encrypted channel, sealed frames ====>  helper
   |  |  \                     |                         |  |  \
 app project agents          relay                     app project agents
```

- **The host owns the room.** The host's helper holds the comments, the roles and the newest version of each file. There is no central server and no account.
- **The relay** connects helpers. It is part of the host's helper. It forwards sealed frames and cannot open them. `devroom relay` runs only the relay.
- **The window** is a React page that the helper serves on `localhost`. The app is in a frame on the next port, so the browser keeps the two apart.

## Packages

| Package | Job |
|---|---|
| `internal/cli` | Commands, and the MCP server for agents |
| `internal/helper` | The window, the app proxy, agents, translation, the tunnel |
| `internal/room` | The state of the room and all permission checks |
| `internal/link` | One encrypted connection between a teammate and the host |
| `internal/relay` | Forwards sealed frames |
| `internal/secure` | Invites, the Noise handshake, passwords |
| `internal/syncer` | Watches files, versions, merges, conflicts, backups |
| `internal/files` | Decides which files can leave the computer |
| `internal/agents` | Sarvam agent, Claude Code, Codex |
| `internal/sarvam` | Sarvam API client |
| `internal/detect` | Finds the project and its dev server |
| `internal/protocol` | Message types, limits and validation |
| `web/` | The window, and the layer that draws cursors in the app |

## How a comment becomes a change

1. A person clicks an element and types. The layer in the app describes the element: CSS path, ID, test ID, text, and the heading before it.
2. The host's helper sends the comment to Sarvam. Prism finds the kind: task, question or chat. Sarvam 105B writes the task.
3. The card appears in all windows. Nothing runs yet.
4. A person who can edit clicks **Send**. Their own helper starts their own agent in their own copy of the project.
5. Code sync sends the changed files to the others, and each app updates.

## How a document becomes comments

1. The window asks the layer in the app for the visible elements of the page.
2. The helper sends the file to Sarvam Document AI, which returns the text.
3. Sarvam 105B finds the requests in the text, and picks an element for each one. If it is not sure, it picks none.
4. The person checks, changes or removes requests. Then the window sends them as normal comments.

## Code sync

The host has one numbered version of each file.

1. A helper sends a change with the number of the version that it started from.
2. If that is the newest version, the host takes the change and sends it to the others.
3. If not, the helper gets the newest version, merges on its own computer, and sends the result.

So a conflict always goes to a person who made one of the changes.

- The merge is a three-way merge by line. Devroom merges from the start and from the end of the file, and asks Git for a second opinion with `git merge-file` on temporary copies. If the results are different, Devroom asks a person.
- When a person joins, files that are different are listed. Nothing changes until the person decides.
- If the Git branch changes, or more than 25 files change together, sync pauses and asks.
- Devroom saves a file before it replaces it. It keeps the last 1,000 versions, outside the project.

## Finding an element again

A comment has a CSS path and a description of its element. When the page changes, the layer tries the path first, then compares ID, test ID, tag, text and heading. If no element is a good match, the card says that the element is not on the page.

Limits: elements in a cross-origin frame or in a closed shadow root cannot get a comment. Devroom does not know the source line of an element. The agent finds the code by search.

## Stored data

Devroom stores its data in `~/.config/devroom` on Linux: your key, your identity, settings, comments, undo data and saved versions. Set `DEVROOM_HOME` to use another folder.
