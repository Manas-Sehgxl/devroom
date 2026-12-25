# Devroom

A shared room on top of the web app that your team builds. Everyone sees the same page, points at things, and says what to change the way they normally talk. [Sarvam](https://www.sarvam.ai) makes a clear task from it, and a coding agent does the work.

![The Devroom window: two people, a live app with cursors, and a task board. The Sarvam agent works on a button.](docs/screenshot.png)

A photo of a client's notes becomes comments, each on the element that it is about:

![Five requests that Sarvam found in a photo of notes, four of them with their element on the page.](docs/notes.png)

> This is an early version, and it changes each day. It is an entry for the [Sarvam Year-End Hackathon](https://www.sarvam.ai/year-end-hackathon).

## What works now

- **A window with your live app in it.** Devroom finds your dev server, or shows a plain HTML project itself.
- **Live cursors** for each person, attached to page elements. Press `/` to say something next to your cursor.
- **Comments on elements.** Press `C`, click an element, and type. A comment stays with its element when the page changes.
- **Clear tasks from casual comments.** "yeh button dikhta hi nahi hai" becomes *Make the "Send invoice" button larger and brighter.* Sarvam Prism finds which comments are tasks, and Sarvam 105B writes them.
- **Agents that change the code.** The built-in agent runs on Sarvam 105B, or on another Token Factory model that you choose. Devroom also starts Claude Code and Codex, if you have them. Each person can give a task to their own agents. You approve each task. You can undo it later, and changes that other people made after it stay.
- **Notes from a client become tasks.** Add a PDF, a Word file or a photo of notes. Sarvam Document AI reads it, and Sarvam 105B puts each request on the element that it is about. You check the list before your team gets it.
- **Answers about the project.** "Ye purple wale bars kya dikhate hain?" is a question, not a task. Sarvam reads the code and answers in the thread.
- **Code sync.** People who can edit get each other's changes in less than a second. Changes in different lines merge automatically. If two people change the same lines, Devroom asks. Sarvam can suggest a merge, and you read it before you use it. Devroom saves each file before it replaces it, and `devroom restore` puts it back.
- **A summary when you return.** "What did I miss?" tells you in your language.
- **Your voice, if you want.** Click the microphone and talk. Sarvam Dictate writes the comment, and you can change it before you send it. Bulbul can read finished tasks aloud.
- **Your own language.** Comments, tasks and results appear in the language that you choose.
- **Private rooms.** Helpers use end-to-end encryption. The host sets roles and a password.

## Not complete

- We use Devroom on Linux with Chrome. The Go tests also pass on macOS and Windows, but nobody has used the window there.
- All tests with two people used one computer. One of them went through a public Cloudflare tunnel.
- We tested notes from a client with a printed picture, not with real handwriting.
- Cursor can connect through MCP, but nobody has tested it. Codex works when Devroom starts it.
- Devroom does not know the source line of an element. The agent finds the code by search.
- A teammate who has no copy of the project can see and write comments, but sees the app only after they get the code.

## Start

You need Go 1.26 or later.

```sh
go install github.com/Manas-Sehgxl/devroom/cmd/devroom@latest
devroom key        # add your Sarvam API key
cd your-project
devroom            # opens the window
```

Click **Invite** and send the command to a teammate. They run it in their copy of the project, or in an empty folder to get the code from the room:

```sh
devroom join '<invite link>'
```

For people on other computers, click **Make a link for other computers**. This needs [cloudflared](https://github.com/cloudflare/cloudflared/releases).

`devroom help` shows all commands.

## More

- [Architecture](docs/architecture.md)
- [Security](docs/security.md)
- [Agents](docs/agents.md): Claude Code, Codex and Cursor from your own terminal
- [Invites, tunnels and relays](docs/relay.md)
- [Test with two people on one computer](docs/two-user-test.md)

## Security

- The invite has its keys after the `#`, so a browser does not send them to a server.
- Helpers use the Noise protocol (`XKpsk3`, X25519, AES-256-GCM, SHA-256). The relay sees the room ID, IP addresses, times and sizes. It cannot see names, comments or code.
- The host checks each command against the role of the person.
- A comment never starts an agent. Only the owner of an agent can give it a task.
- The Sarvam agent can open only source files in the project. It cannot open secrets or start programs. Claude Code runs with file tools only.
- Code goes only to people who can edit. `.env` files, keys, dotfiles, ignored files, packages, build output, lockfiles, logs and binary files never leave the computer.
- A teammate's change to a file that can run programs, such as `package.json` or `vite.config.js`, needs your approval.
- Devroom never runs a Git command that changes your repository.
- Your Sarvam key stays on your computer. If the host has a key, all comments in the room go to Sarvam. The code that the Sarvam agent reads goes there too.
- No one has done an independent security review.

## Build

```sh
cd web && npm ci && npm run build && cd ..
go build ./cmd/devroom
go test -race ./...
cd web && npm run e2e    # two helpers and two browsers, needs Google Chrome
```

## License

[MIT](LICENSE). The window contains the fonts Figtree and Schibsted Grotesk, which have the SIL Open Font License.
