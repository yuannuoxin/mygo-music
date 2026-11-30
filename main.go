package main

import (
	"log"

	"mygo-music/internal/app"
	_ "mygo-music/internal/openwith"
)

func main() {
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
