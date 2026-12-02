package main

import "os"

func main() {
	_ = os.Getenv("X")
}

func helper() {
	os.Exit(0) // не main.main — не должно срабатывать
}
