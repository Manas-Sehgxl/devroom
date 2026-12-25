# Test with two people on one computer

You need two copies of a project, and two settings folders, so that Devroom sees two people.

```sh
git clone https://github.com/Manas-Sehgxl/devroom && cd devroom
go build ./cmd/devroom
cp -r examples/html /tmp/one && cp -r examples/html /tmp/two

# Terminal 1
DEVROOM_HOME=/tmp/home-one ./devroom -dir /tmp/one -name Asha -role edit

# Terminal 2, with the invite from terminal 1
DEVROOM_HOME=/tmp/home-two ./devroom join '<invite link>' -dir /tmp/two -name Karthik
```

To use Sarvam, run `devroom key` once with each `DEVROOM_HOME`.

| Do this | You see |
|---|---|
| Move the mouse over the app in one window | The cursor in the other window |
| Press `C`, click **Send invoice**, write a comment | A pin and a card in both windows |
| Click **Send** on the card | The agent at the element, then the change in both apps |
| Change a colour in `/tmp/two/style.css` | Both apps change |
| Make a file `/tmp/two/.env` | It does not arrive in `/tmp/one` |
| Stop terminal 1 with Ctrl+C | Terminal 2 says that the room is closed |

For React and Next.js, use the other folders in `examples/`, run `npm install`, and start each dev server on its own port.

The same test runs automatically with `npm run e2e` in `web/`.
