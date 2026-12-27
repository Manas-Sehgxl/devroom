# Security

No one has done an independent security review of Devroom. Use it with people you trust, on projects where you accept that risk.

## Who can do what

| Role | See the room | Comment | Get and change code | Give tasks to their own agents | Change roles |
|---|---|---|---|---|---|
| view | yes | no | no | no | no |
| comment | yes | yes | no | no | no |
| edit | yes | yes | yes | yes | no |
| host | yes | yes | yes | yes | yes |

The host's helper checks each command. A changed client gets no more rights. Code messages go only to people who can edit.

## The connection

- An invite contains the public key of the host and a 256-bit secret. Both are after the `#`, so a browser does not send them to a server.
- Helpers use the Noise protocol, `XKpsk3` with X25519, AES-256-GCM and SHA-256. The teammate knows that it talks to the right host. A replayed or changed frame ends the connection.
- An optional password is checked inside the encrypted channel, with Argon2id and a limit on wrong tries.
- The relay sees the room ID, IP addresses, times and sizes. It does not see names, comments, code or keys. The same is true for Cloudflare, if you use a tunnel.

**An invite is a key.** Anyone who has it can join, until you close the room. Set a password if you send it through a public channel.

**If you remove a person**, Devroom refuses their identity. A person who still has the invite can make a new identity and join again. To keep them out, change the password, or close the room and start a new one.

## Your computer

- The window needs a private token. It checks the `Host` and `Origin` of each request, so another web site cannot control it.
- The window can show and save only the project files that Devroom can share. Secret files, ignored files, and links that lead out of the project are not in it. The start screen can list the folders of your user, to let you choose a project.
- The app that you build is on another origin than the window. It cannot read the window or its token. The app *can* send wrong cursor positions, because the layer runs inside its page.
- A cursor and a comment include the text of the element under them. All people in the room can see that text.
- Paths from other people are checked. Devroom does not follow links out of the project.
- Devroom never commits, pushes, resets or changes branches.

## Files that never leave

`.env` files, private keys, credential files, all files that start with a dot, `node_modules`, `.git`, lockfiles, build output, logs, binary files, files over 384 KB, all that `.gitignore` covers, and text that looks like a private key or a token.

`.gitignore` also counts in a folder that is not a Git repository. If Git is not installed, Devroom shares nothing from a folder that has a `.gitignore`.

This list cannot find each secret. Do not write secrets into source files.

## Files that can run programs or steer an agent

A teammate's change to `package.json`, `vite.config.js`, `CLAUDE.md`, `AGENTS.md` and similar files waits for your approval. Your approval is only for the version that you looked at. Other source files also run, in your app and your dev server. Give the edit role only to people you trust with that.

## Agents

- A comment never starts an agent. The owner of the agent must click **Send**.
- Text from the room goes to an agent as data, with a warning. A clever text can still mislead a model, so read the task before you send it.
- The Sarvam agent can list, search, read and change source files. It cannot open private files or start programs. It writes its changes together at the end, so a failed run does not change your app.
- Claude Code runs with file tools only. Codex runs in its own sandbox, which permits changes in the project.
- Agents that connect through MCP run in your terminal with the permissions that you gave them there.

## What goes to Sarvam

Only the helper of a person who has a key sends data to Sarvam:

- comments, tasks and replies of everyone in the room. The host's helper sends them to make tasks. Each person's own helper sends them to translate. If the host has a key, the comments of all teammates go to Sarvam
- file names and the files that the Sarvam agent opens
- the lines around a conflict, if you click **Ask Sarvam to merge**
- your recording, if you use the microphone
- a document that you add, together with the visible text of the page. Sarvam can keep documents for up to 45 days
