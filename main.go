package main

import (
	"fmt"
	"log"

	"github.com/bhaskarbachi/go_dsa/stack"
)

func main() {
	s := stack.New[int]()
	s.Push(1)
	s.Push(3)
	fmt.Println(s.Pop())
	fmt.Println(s.Peek())
	fmt.Println(s.Pop())
	fmt.Println(s.Pop())

	correct, err := stack.BracketLinter("( var x = { y: [1, 2, 3] } )")
	if err != nil {
		log.Println(err)
	}
	if correct {
		fmt.Println("brackets mathcing is correct")
	}

	correct, err = stack.BracketLinter("(var x = { y: [1, 2, 3] } }")
	if err != nil {
		log.Println(err)
	}
	if correct {
		fmt.Println("brackets mathcing is correct")
	}
}
