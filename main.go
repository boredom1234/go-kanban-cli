package main

import (
	"fmt"
	"os"

	tb "github.com/nsf/termbox-go"
)

func main() {
	tasks, err := loadTasks()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading tasks: %v\n", err)
		os.Exit(1)
	}

	if err := tb.Init(); err != nil {
		fmt.Fprintf(os.Stderr, "Error initializing termbox: %v\n", err)
		os.Exit(1)
	}
	defer tb.Close()

	tb.SetOutputMode(tb.OutputNormal)
	tb.HideCursor()

	board := newBoard(tasks)

	render(board)

	for {
		ev := tb.PollEvent()
		if !handleEvent(board, ev) {
			break
		}
		if board.mode != ModeEdit {
			tb.HideCursor()
		}
		render(board)
	}
}
