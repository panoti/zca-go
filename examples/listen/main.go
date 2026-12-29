// Command listen logs in with a saved session (see examples/login) and prints what arrives until Ctrl+C.
//
//	go run ./examples/listen -session ~/.zca/session.json
//
// Zalo Web must be closed. If it is opened, Zalo ends this connection, and the program stops.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"

	zca "github.com/panoti/zca-go"
	"github.com/panoti/zca-go/model"
)

func main() {
	file := flag.String("session", "session.json", "the saved session")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, *file); err != nil && !errors.Is(err, context.Canceled) {
		log.Fatal(err)
	}
}

func run(ctx context.Context, file string) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	var credentials zca.Credentials
	if err := json.Unmarshal(data, &credentials); err != nil {
		return err
	}
	client, err := zca.Login(ctx, credentials, zca.Options{})
	if errors.Is(err, zca.ErrSessionRefused) {
		return fmt.Errorf("the session is over, run examples/login again: %w", err)
	}
	if err != nil {
		return err
	}
	ended := client.Listen(ctx, show)
	// Cookies change while the client runs.
	if data, err := json.Marshal(client.Credentials()); err == nil {
		if err := os.WriteFile(file, data, 0o600); err != nil {
			log.Print(err)
		}
	}
	return ended
}

func show(event zca.Event) {
	switch e := event.(type) {
	case *model.Message:
		content := e.Data.Content.Text
		if e.Data.Content.Object != nil {
			content = "[" + e.Data.MsgType + "]"
		}
		fmt.Printf("%s in %s: %s\n", e.Data.DName, e.ThreadID, content)
	case *model.Connected:
		fmt.Println("connected")
	case *model.Disconnected:
		fmt.Println("disconnected:", e.Code, e.Reason)
	default:
		fmt.Printf("%T\n", event)
	}
}
