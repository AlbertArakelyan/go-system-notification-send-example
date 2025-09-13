package main

import (
	"log"

	"github.com/gen2brain/beeep"
)

type Person struct {
	Name string
	Age  int
}

func main() {
	log.Println("Hello, World!")

	beeep.AppName = "MyApp"

	err := beeep.Notify("Greetings", "Hello, World!", "icon.png")
	if err != nil {
		panic(err)
	}
}
