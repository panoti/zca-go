# zca-go

[![CI](https://github.com/panoti/zca-go/actions/workflows/ci.yml/badge.svg)](https://github.com/panoti/zca-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/panoti/zca-go.svg)](https://pkg.go.dev/github.com/panoti/zca-go)

Unofficial Zalo API for Go. It is [zca-js](https://github.com/RFS-ADRENO/zca-js) ported call by call, and works with personal
accounts by acting as Zalo Web.

> [!WARNING]
> This is not made or approved by Zalo, and Zalo's terms may forbid it. **Your account can be restricted or closed.**
> Don't use it for mass messages, advertising or friend requests to strangers.

> [!NOTE]
> **Early version, not tried with the real Zalo yet.** It is tested against recordings of zca-js and a pretend Zalo. The API can
> still change.

| Works | Not there yet |
|---|---|
| QR login, login with a saved session, logout | Photos, files, video, voice, stickers |
| Live events: messages, reactions, recalls, typing, seen, delivered, groups, friends | Sending reactions, recalls, typing, seen |
| Sending text with styles, mentions, quotes | Message history from the phone |
| Reading friends, groups, members, user info, old messages | Changing groups, friends, profile, settings |

## Installation

Needs Go 1.26 or newer.

```sh
go get github.com/panoti/zca-go@main
```

## Documentation

- [API reference](https://pkg.go.dev/github.com/panoti/zca-go) on pkg.go.dev: the login. The calls are in
  [`api`](https://pkg.go.dev/github.com/panoti/zca-go/api), messages and events in
  [`model`](https://pkg.go.dev/github.com/panoti/zca-go/model).
- Calls have the names of zca-js: `api.getUserInfo()` is `client.GetUserInfo()`, so its
  [documentation](https://zca-js.tdung.com) helps here too.
- [`upstream/files.json`](upstream/files.json): what is ported, and from which zca-js commit.
- [`docs/PORTING.md`](docs/PORTING.md): how to port a call, and where we differ from zca-js on purpose.

## Basic Usages

```go
import (
	zca "github.com/panoti/zca-go"
	"github.com/panoti/zca-go/api"
	"github.com/panoti/zca-go/model"
)
```

### Log in with a QR code

```go
client, err := zca.LoginQR(ctx, zca.Options{}, func(e zca.QREvent) {
	switch e.Type {
	case zca.QRCodeGenerated: // can come twice: Zalo sometimes wants a second scan
		os.WriteFile("qr.png", e.Image, 0o600)
	case zca.QRCodeScanned:
		fmt.Println("Confirm on the phone,", e.DisplayName)
	}
})
```

### Log in again without a QR code

```go
// Save this after the login and now and then, because cookies change. Treat it like a password.
data, err := json.Marshal(client.Credentials())

// Later:
var credentials zca.Credentials
err = json.Unmarshal(data, &credentials)
client, err = zca.Login(ctx, credentials, zca.Options{})
```

### Receive

```go
// Blocks until ctx is cancelled or the connection is over for good.
err := client.Listen(ctx, func(event zca.Event) {
	switch e := event.(type) {
	case *model.Message:
		fmt.Println(e.Data.DName, "in", e.ThreadID, "wrote", e.Data.Content.Text)
	case *model.Reaction, *model.Undo, *model.Typing, *model.SeenMessages:
		// ...
	}
})
```

- Events come one at a time, in order. The handler may make calls; the next event waits meanwhile.
- Your own messages arrive too, with `IsSelf`, also those from the phone.
- `Listen` reconnects by itself. `model.Connected` comes after every reconnect; ask for what was missed with
  `client.RequestOldMessages`.
- Only one web session per account works at a time. Opening Zalo Web ends `Listen` with `ErrKicked`.

### Send

```go
// To a person
sent, err := client.SendMessage(ctx, model.MessageContent{Msg: "Hello"}, userID, model.ThreadUser)

// To a group, as a reply to a received message, with bold text and a mention
sent, err = client.SendMessage(ctx, model.MessageContent{
	Msg:      "@An hello",
	Quote:    model.NewQuote(message),
	Mentions: []model.Mention{{UID: userID, Pos: 0, Len: 3}},
	Styles:   []model.Style{{Start: 4, Len: 5, St: model.StyleBold}},
}, groupID, model.ThreadGroup)
```

Positions are counted as in JavaScript, where an emoji is 2: use `model.CountUTF16`.

### Read friends and groups

```go
friends, err := client.GetAllFriends(ctx, api.GetAllFriendsOptions{})
groups, err := client.GetAllGroups(ctx)
info, err := client.GetGroupInfo(ctx, groupID)
```

### Handle errors

| Error (`errors.Is`, `errors.As`) | Meaning | What to do |
|---|---|---|
| `zca.ErrKicked` | Zalo Web or another client took over | Stop, don't reconnect |
| `zca.ErrSessionRefused` | The saved session is over | New QR login |
| `zca.ErrQRExpired`, `zca.ErrQRDeclined` | Not scanned in time, or refused on the phone | Call `LoginQR` again |
| `*zca.APIError` | Zalo refused a call; it has the code | Look at the code |
| anything else | Network, or Zalo is down | Try again later, slower each time |

## Example

A bot that answers "ping" with "pong", using a session saved by [`examples/login`](examples/login/main.go):

```go
package main

import (
	"context"
	"encoding/json"
	"log"
	"os"

	zca "github.com/panoti/zca-go"
	"github.com/panoti/zca-go/model"
)

func main() {
	ctx := context.Background()
	data, err := os.ReadFile("session.json")
	if err != nil {
		log.Fatal(err)
	}
	var credentials zca.Credentials
	if err := json.Unmarshal(data, &credentials); err != nil {
		log.Fatal(err)
	}
	client, err := zca.Login(ctx, credentials, zca.Options{})
	if err != nil {
		log.Fatal(err)
	}
	log.Fatal(client.Listen(ctx, func(event zca.Event) {
		m, ok := event.(*model.Message)
		if !ok || m.IsSelf || m.Data.Content.Text != "ping" {
			return
		}
		reply := model.MessageContent{Msg: "pong", Quote: model.NewQuote(m)}
		if _, err := client.SendMessage(ctx, reply, m.ThreadID, m.Type); err != nil {
			log.Print(err)
		}
	}))
}
```

| More | |
|---|---|
| [`examples/login`](examples/login/main.go) | QR login, saves the session: `go run ./examples/login` |
| [`examples/listen`](examples/listen/main.go) | Prints what arrives: `go run ./examples/listen` |

## Thanks

To the authors of [zca-js](https://github.com/RFS-ADRENO/zca-js), who did the hard part.

## License

[MIT](LICENSE). The licence of zca-js is in [`THIRD_PARTY.md`](THIRD_PARTY.md).
