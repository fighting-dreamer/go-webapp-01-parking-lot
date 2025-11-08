package main

import (
	"fmt"
	"log"
)

func LoadApp() *App {
	return &App{
		Server: NewCustomHTTPServer(8080, true),
	}
}

func main() {
	fmt.Println("Hello World")
	app := LoadApp()
	fmt.Println("APP loaded")
	log.Default().Println("app loaded and logging")
	err := app.Server.Run()

	if err != nil {
		fmt.Println("Sever didnt ran : ", err)
	}
}
