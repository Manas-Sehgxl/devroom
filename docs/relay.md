# Invite people on other computers

## The easy way

Install [cloudflared](https://github.com/cloudflare/cloudflared/releases). Then click **Invite** and **Make a link for other computers**, or start with `devroom -tunnel`. You need no account. The address works until you close the room.

## Your own tunnel

```sh
devroom -listen 127.0.0.1:4000 -public https://room.example.com
```

Point your tunnel at port 4000. It must support WebSockets.

## Your own relay

Run this on a server, behind a web server that adds HTTPS:

```sh
devroom relay -listen 127.0.0.1:4000
```

A Caddy configuration for it:

```
relay.example.com {
	reverse_proxy 127.0.0.1:4000
}
```

Then use it for all your rooms:

```sh
devroom config relay https://relay.example.com
```

The relay stores nothing. We have tested the Cloudflare tunnel. We have not tested a relay on a public server.
