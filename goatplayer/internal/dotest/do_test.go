package dotest

import (
	"context"
	"fmt"
	"log"
	"testing"

	"golang.design/x/clipboard"
)

func TestXxx(t *testing.T) {
	fmt.Println("-- test for the clipboard")
	// Call Init once, before anything else. It fails if there is no
	// clipboard to talk to, such as on a Linux server with no display.
	if err := clipboard.Init(); err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	// Copy.
	if _, err := clipboard.Write(ctx, clipboard.FmtText, []byte("hello, world")); err != nil {
		log.Fatal(err)
	}

	// Paste.
	b, err := clipboard.Read(ctx, clipboard.FmtText)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(b)) // hello, world
}
