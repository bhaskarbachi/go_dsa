package main

import (
	"github.com/bhaskarbachi/go_dsa/queue"
)

func main() {
	printer := queue.NewPrinter()
	printer.Add("task 1")
	printer.Add("task 2")
	printer.Add("task 3")

	printer.Run()

}
