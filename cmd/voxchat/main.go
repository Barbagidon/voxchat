package main

import (
	"log"

	"github.com/Barbagidon/voxchat/internal/app"
)

func main() {
	a := app.New()

	if err := a.Run(); err != nil {
		log.Fatal(err)
	}
}
