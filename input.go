package main

import (
	tb "github.com/nsf/termbox-go"
)

// handleEvent processes a termbox event and returns false if the app should quit
func handleEvent(b *Board, ev tb.Event) bool {
	if ev.Type == tb.EventResize {
		tb.Sync()
		return true // just re-render
	}
	if ev.Type != tb.EventKey {
		return true
	}

	switch b.mode {
	case ModeEdit:
		return handleEditKey(b, ev)
	case ModeConfirmDelete:
		return handleConfirmKey(b, ev)
	case ModeFilter:
		return handleFilterKey(b, ev)
	default:
		return handleNormalKey(b, ev)
	}
}

func handleNormalKey(b *Board, ev tb.Event) bool {
	if b.showHelp {
		b.showHelp = false
		return true
	}

	switch ev.Key {
	case tb.KeyArrowLeft:
		if ev.Mod == tb.ModAlt {
			b.moveTaskLeft()
			saveTasks(b.tasks)
		} else {
			if b.activeCol > 0 {
				b.activeCol--
			}
		}
	case tb.KeyArrowRight:
		if ev.Mod == tb.ModAlt {
			b.moveTaskRight()
			saveTasks(b.tasks)
		} else {
			if b.activeCol < ColCount-1 {
				b.activeCol++
			}
		}
	case tb.KeyArrowUp:
		if b.cursors[b.activeCol] > 0 {
			b.cursors[b.activeCol]--
		}
	case tb.KeyArrowDown:
		tasks := b.columnTasks(b.activeCol)
		if b.cursors[b.activeCol] < len(tasks)-1 {
			b.cursors[b.activeCol]++
		}
	case tb.KeyEsc:
		if len(b.filterText) > 0 {
			b.filterText = nil
			// Clamp cursors since the lists just got longer
			for i := Column(0); i < ColCount; i++ {
				b.clampCursor(i)
			}
		}
	}

	switch ev.Ch {
	case 'h':
		if b.activeCol > 0 {
			b.activeCol--
		}
	case 'l':
		if b.activeCol < ColCount-1 {
			b.activeCol++
		}
	case 'j':
		tasks := b.columnTasks(b.activeCol)
		if b.cursors[b.activeCol] < len(tasks)-1 {
			b.cursors[b.activeCol]++
		}
	case 'k':
		if b.cursors[b.activeCol] > 0 {
			b.cursors[b.activeCol]--
		}
	case 'H':
		b.moveTaskLeft()
		saveTasks(b.tasks)
	case 'L':
		b.moveTaskRight()
		saveTasks(b.tasks)
	case 'J':
		b.moveTaskDown()
		saveTasks(b.tasks)
	case 'K':
		b.moveTaskUp()
		saveTasks(b.tasks)
	case '/':
		b.mode = ModeFilter
		b.filterText = nil
	case 'a':
		b.startAdd()
	case 'e':
		b.startEdit()
	case 'E':
		b.exportMarkdown()
	case 'd':
		if _, ok := b.currentTask(); ok {
			b.mode = ModeConfirmDelete
		}
	case 'x':
		b.archiveCurrentTask()
		b.clampCursor(b.activeCol)
		saveTasks(b.tasks)
	case '?':
		b.showHelp = true
	case 'q':
		return false
	}

	return true
}

func handleConfirmKey(b *Board, ev tb.Event) bool {
	switch ev.Ch {
	case 'y', 'Y':
		if t, ok := b.currentTask(); ok {
			b.deleteTask(t.ID)
			b.clampCursor(b.activeCol)
			saveTasks(b.tasks)
		}
		b.mode = ModeNormal
	case 'n', 'N':
		b.mode = ModeNormal
	}
	switch ev.Key {
	case tb.KeyEsc:
		b.mode = ModeNormal
	}
	return true
}

func handleEditKey(b *Board, ev tb.Event) bool {
	es := &b.editState

	switch ev.Key {
	case tb.KeyEnter:
		b.confirmEdit()
		saveTasks(b.tasks)
		tb.HideCursor()
		return true
	case tb.KeyEsc:
		b.cancelEdit()
		tb.HideCursor()
		return true
	case tb.KeyTab:
		if es.field == FieldTitle {
			es.field = FieldDesc
		} else {
			es.field = FieldTitle
		}
		return true
	}

	// Route to active field
	if es.field == FieldTitle {
		es.title, es.titleCursor = editRunes(es.title, es.titleCursor, ev)
	} else {
		es.description, es.descCursor = editRunes(es.description, es.descCursor, ev)
	}
	return true
}

func editRunes(runes []rune, cursor int, ev tb.Event) ([]rune, int) {
	switch ev.Key {
	case tb.KeyBackspace, tb.KeyBackspace2:
		if cursor > 0 {
			runes = append(runes[:cursor-1], runes[cursor:]...)
			cursor--
		}
	case tb.KeyDelete:
		if cursor < len(runes) {
			runes = append(runes[:cursor], runes[cursor+1:]...)
		}
	case tb.KeyArrowLeft:
		if cursor > 0 {
			cursor--
		}
	case tb.KeyArrowRight:
		if cursor < len(runes) {
			cursor++
		}
	case tb.KeyHome:
		cursor = 0
	case tb.KeyEnd:
		cursor = len(runes)
	case tb.KeySpace:
		runes = append(runes[:cursor], append([]rune{' '}, runes[cursor:]...)...)
		cursor++
	default:
		if ev.Ch != 0 {
			runes = append(runes[:cursor], append([]rune{ev.Ch}, runes[cursor:]...)...)
			cursor++
		}
	}
	return runes, cursor
}

func handleFilterKey(b *Board, ev tb.Event) bool {
	switch ev.Key {
	case tb.KeyEsc, tb.KeyEnter:
		b.mode = ModeNormal
		// When filter is finalized or aborted, clamp all cursors
		for i := Column(0); i < ColCount; i++ {
			b.clampCursor(i)
		}
		return true
	case tb.KeyBackspace, tb.KeyBackspace2:
		if len(b.filterText) > 0 {
			b.filterText = b.filterText[:len(b.filterText)-1]
		}
	case tb.KeySpace:
		b.filterText = append(b.filterText, ' ')
	default:
		if ev.Ch != 0 {
			b.filterText = append(b.filterText, ev.Ch)
		}
	}

	// Dynamically clamp cursor while typing so it doesn't go out of bounds
	for i := Column(0); i < ColCount; i++ {
		b.clampCursor(i)
	}

	return true
}
