# Devroom

An encrypted room for people who build together, where each person uses their own language.

A teammate writes in Hindi. You read it in Tamil, or in English. Sarvam does the translation, and the original text is always there.

This is an early version for the [Sarvam Year-End Hackathon](https://www.sarvam.ai/year-end-hackathon). The goal is a shared room on top of the web app that a team builds, with live cursors, comments and coding agents.

## What works now

- One program, written in Go. It contains the room, the relay and the commands.
- An invite link. Its keys are after the `#`, so a browser does not send them to a server.
- End-to-end encryption between each teammate and the host. The relay forwards the frames but cannot read them.
- Group chat in the terminal, in 11 languages.
- Translation with Sarvam 105B. If that fails, Devroom uses Sarvam Translate.

## Not complete

These parts are planned. They are not in this version:

- The room inside the browser: cursors, comments on page elements, and the dock
- Coding agents: the built-in Sarvam agent, Claude Code, Codex and Cursor
- Code sync, merge, conflict choices and restore
- View, comment and edit permissions, and room passwords
- Reconnection after a network failure
- Voice input

## Try it

You need Go 1.26 or later.

```sh
go install github.com/Manas-Sehgxl/devroom/cmd/devroom@latest
```

Open a room:

```sh
devroom -name Asha -lang hindi
```

Devroom shows a `devroom join '...'` command. Run it in a second terminal, and add a name and a language before the link:

```sh
devroom join -name Karthik -lang tamil '<invite link>'
```

Type a message and press Enter. `/people` shows who is in the room. `/quit` leaves.

### Translation

Each person uses their own [Sarvam API key](https://indus.sarvam.ai/key-management). Set `SARVAM_API_KEY`, or put this line in `~/.config/devroom/env`:

```
SARVAM_API_KEY=your-key
```

The key stays on your computer. When you receive a message in another language, your computer sends its text to Sarvam. Without a key, the room works and messages stay in their original language.

### Other computers

The default link works only on your computer. To invite someone else, make port 4100 available with a tunnel and give Devroom the tunnel address:

```sh
devroom -public https://your-tunnel.example
```

This version was tested on one computer. A test through a public tunnel is still to do.

You can also run `devroom relay` on a server and open the room with `devroom -relay https://your-relay.example`.

## Security

- Helpers use the Noise protocol (`XKpsk3`, X25519, AES-256-GCM, SHA-256). A teammate needs the secret in the link. The host must prove that it owns the key in the link.
- Changed, repeated or missing frames end the connection.
- The relay can see the room ID, IP addresses, connection times, and the size and number of messages. It cannot see names, languages or text.
- The host can read all messages in the room. So can each teammate.
- Anyone with the full link can join. Send it only to people that you trust. The link stops working when the host closes the room.
- No one has done an independent security review.

## Tests

```sh
go test -race ./...
DEVROOM_LIVE=1 go test -run Live -v ./internal/sarvam   # uses your key and some credits
```
