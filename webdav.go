package main

import (
	"GameNode/cmd/webdav"
	"math/rand"
	"time"
)

func main() {
	rand.Seed(time.Now().UnixNano())

	webdav.Startup()
}
