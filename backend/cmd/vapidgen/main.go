// Command vapidgen prints a Web Push VAPID key pair as environment lines.
//
// Usage (from backend/):
//
//	go run ./cmd/vapidgen >> ../.env
//
// The private key is a secret: keep it server-side and never commit it.
package main

import (
	"fmt"
	"os"

	webpush "github.com/SherClockHolmes/webpush-go"
)

func main() {
	privateKey, publicKey, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		fmt.Fprintln(os.Stderr, "vapidgen:", err)
		os.Exit(1)
	}

	fmt.Printf("VAPID_PUBLIC_KEY=%s\n", publicKey)
	fmt.Printf("VAPID_PRIVATE_KEY=%s\n", privateKey)
}
