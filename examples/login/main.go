// Command login logs in with a QR code and saves the session, so that later logins need no QR code.
//
//	go run ./examples/login -session ~/.zca/session.json
//
// Open the picture it names, scan it with Zalo on the phone and confirm there.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"

	zca "github.com/panoti/zca-go"
)

func main() {
	file := flag.String("session", "session.json", "where to save the session; whoever has this file has the account")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, *file); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, file string) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return err
	}
	picture := filepath.Join(filepath.Dir(file), "qr.png")
	defer os.Remove(picture)
	client, err := zca.LoginQR(ctx, zca.Options{}, func(e zca.QREvent) {
		switch e.Type {
		case zca.QRCodeGenerated:
			if err := os.WriteFile(picture, e.Image, 0o600); err != nil {
				log.Print(err)
			}
			fmt.Println("Scan", picture, "(it is a new code each time this line appears)")
		case zca.QRCodeScanned:
			fmt.Println("Scanned by", e.DisplayName, "- confirm on the phone")
		}
	})
	if err != nil {
		return err
	}
	data, err := json.Marshal(client.Credentials())
	if err != nil {
		return err
	}
	if err := os.WriteFile(file, data, 0o600); err != nil {
		return err
	}
	fmt.Println("Logged in as", client.GetOwnID(), "- session saved in", file)
	return nil
}
