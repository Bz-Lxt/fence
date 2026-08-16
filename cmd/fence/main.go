package main

import (
	"fmt"
	"os"

	"github.com/Bz-Lxt/fence"
)

func main() {
	r := fence.New()
	tok := r.Issue()
	r.Advance()
	if err := r.Check(tok); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Fprintln(os.Stderr, "old token should be stale")
	os.Exit(1)
}
