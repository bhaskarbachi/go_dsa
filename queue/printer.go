package queue

import (
	"errors"
	"fmt"
)

var ErrDequeueTask = errors.New("can't dequeue task")

type printer struct {
	tasks queue[string]
}

func NewPrinter() *printer {
	return &printer{}
}

func (p *printer) Add(task string) {
	p.tasks.Enqueue(task)
}

func (p *printer) Run() error {

	for p.tasks.Size() > 0 {
		task, err := p.tasks.Dequeue()
		if err != nil {
			return fmt.Errorf("%w: %w", ErrDequeueTask, err)
		}
		fmt.Printf("%s completed\n", task)
	}

	fmt.Println("all tasks are completed")
	return nil
}
