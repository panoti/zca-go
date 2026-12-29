# zca-go

Unofficial Zalo API for Go: [zca-js](https://github.com/RFS-ADRENO/zca-js) ported call by call. It works with personal
accounts by acting as Zalo Web.

> [!WARNING]
> This is not made or approved by Zalo, and Zalo's terms may forbid it. **Your account can be restricted or closed.**
> Don't use it for mass messages, advertising or friend requests to strangers.

**State: early.** Login, receiving and text messages are written and tested against recordings of zca-js and a pretend Zalo.
**Nothing has been tried with the real Zalo yet**, and the API can still change.

| Works like zca-js | Not there yet |
|---|---|
| QR login, login with a saved session, logout | Photos, files, video, voice, stickers |
| Live events: messages, reactions, recalls, typing, seen, delivered, group and friend events | Sending reactions, recalls, typing, seen |
| Text with styles, mentions, quotes, urgency, disappearing messages | Message history from the phone |
| Old messages after a break, cloud messages of a group | Changing groups, friends, profile, settings; everything else |
| Account, friends, groups, group members, user info | |

[`upstream/files.json`](upstream/files.json) lists every zca-js file, its state, and the zca-js commit we match.

## Use

Needs Go 1.26 or newer.

```sh
go get github.com/panoti/zca-go@main
```

```go
import (
	zca "github.com/panoti/zca-go"
	"github.com/panoti/zca-go/model"
)

// The first time: show e.Image, a PNG, and scan it with Zalo on the phone.
client, err := zca.LoginQR(ctx, zca.Options{}, func(e zca.QREvent) { /* ... */ })

// Save this as JSON after the login and now and then, because cookies change. Treat it like a password.
credentials := client.Credentials()

// Later: no QR code.
client, err = zca.Login(ctx, credentials, zca.Options{})

// Blocks until ctx is cancelled or the connection is over for good.
err = client.Listen(ctx, func(event zca.Event) {
	if m, ok := event.(*model.Message); ok && !m.IsSelf && m.Data.Content.Text == "ping" {
		_, err := client.SendMessage(ctx, model.MessageContent{Msg: "pong", Quote: model.NewQuote(m)}, m.ThreadID, m.Type)
		// ...
	}
})
```

Runnable: [`examples/login`](examples/login/main.go) saves a session, [`examples/listen`](examples/listen/main.go) prints
what arrives.

- **One session per account.** Opening Zalo Web ends `Listen` with `ErrKicked`. Don't reconnect by yourself then.
- `Listen` calls the handler for one event at a time, in order. The handler may make calls; events wait meanwhile.
- `Listen` reconnects under Zalo's own rules. `Connected` comes after every reconnect; ask for what was missed with
  `RequestOldMessages`.
- Your own messages arrive too, with `IsSelf`, also those from the phone.

| Error (`errors.Is`, `errors.As`) | Meaning | What to do |
|---|---|---|
| `ErrKicked` | Zalo Web or another client took over | Stop |
| `ErrSessionRefused` | The saved session is over | New QR login |
| `ErrQRExpired`, `ErrQRDeclined` | Not scanned in time, or refused on the phone | Call `LoginQR` again |
| `*APIError` | Zalo refused a call; it has the code | Look at the code |
| anything else | Network, or Zalo is down | Try again later, slower each time |

## Change it

[`docs/PORTING.md`](docs/PORTING.md) says how to port a call, how we keep up with zca-js, and which Go rules we follow.

## Thanks

To the authors of zca-js, who did the hard part. Licences: [`LICENSE`](LICENSE), [`THIRD_PARTY.md`](THIRD_PARTY.md).
