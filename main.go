package main

import (
	"log"

	"lilt/internal/app"
)

func main() {
	prepareCursor()
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
