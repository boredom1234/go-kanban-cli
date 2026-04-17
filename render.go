package main

import (
	"fmt"
	"strings"

	tb "github.com/nsf/termbox-go"
)

// Color palette
const (
	colFg    = tb.ColorWhite
	colBg    = tb.ColorDefault
	colDimFg = tb.ColorDarkGray

	// Active column border/header
	colActiveBorder = tb.ColorGreen
	colActiveHeader = tb.ColorGreen | tb.AttrBold
	// Inactive column border/header
	colInactiveBorder = tb.ColorDarkGray
	colInactiveHeader = tb.ColorWhite | tb.AttrBold

	// Selected task — green accent bar + bold text, no bg fill
	colSelectedTitle = tb.ColorGreen | tb.AttrBold
	colSelectedDesc  = tb.ColorGreen

	// Edit mode
	colEditFg = tb.ColorBlack
	colEditBg = tb.ColorYellow
)

func render(b *Board) {
	tb.Clear(colFg, colBg)
	w, h := tb.Size()

	if b.showHelp {
		renderHelp(w, h)
		tb.Flush()
		return
	}

	for col := Column(0); col < ColCount; col++ {
		x := (int(col) * w) / int(ColCount)
		nextX := (int(col) + 1) * w / int(ColCount)
		colW := nextX - x
		if colW < 12 {
			colW = 12
			x = int(col) * 12
		}

		isActive := col == b.activeCol
		renderColumn(b, col, x, 0, colW, h, isActive)
	}

	renderStatusBar(b, w, h)

	if b.mode == ModeConfirmDelete {
		renderConfirmDelete(w, h)
	} else if b.mode == ModeFilter {
		renderFilterPrompt(b, w, h)
	}

	tb.Flush()
}

func renderColumn(b *Board, col Column, x, y, w, h int, active bool) {
	borderFg := colInactiveBorder
	headerFg := colInactiveHeader
	if active {
		borderFg = colActiveBorder
		headerFg = colActiveHeader
	}

	drawBox(x, y, w, h-2, borderFg, colBg)

	tasks := b.columnTasks(col)
	header := fmt.Sprintf(" %s (%d)", columnNames[col], len(tasks))
	drawString(x+1, y+1, header, w-2, headerFg, colBg)

	for i := 0; i < w; i++ {
		ch := '─'
		if i == 0 {
			ch = '├'
		} else if i == w-1 {
			ch = '┤'
		}
		tb.SetCell(x+i, y+2, ch, borderFg, colBg)
	}

	maxVisibleHeight := h - 5
	cursor := b.cursors[col]

	editingInThisCol := b.mode == ModeEdit && active
	isAddingNew := editingInThisCol && b.editState.isNew
	isEditingExisting := editingInThisCol && !b.editState.isNew

	totalTasks := len(tasks)
	if isAddingNew {
		totalTasks++
	}

	heights := make([]int, totalTasks)
	for i := 0; i < len(tasks); i++ {
		if isEditingExisting && i == cursor {
			heights[i] = 3
		} else {
			t := tasks[i]
			ht := len(textWrap(t.Title, w-6))
			hd := 0
			if t.Description != "" {
				hd = len(textWrap(t.Description, w-6))
			}
			heights[i] = max(1, ht) + hd + 1
		}
	}
	if isAddingNew {
		heights[len(tasks)] = 3
	}

	targetCursor := cursor
	if isAddingNew {
		targetCursor = len(tasks)
	}

	offsetIdx := 0
	for {
		hSum := 0
		for i := offsetIdx; i <= targetCursor && i < totalTasks; i++ {
			hSum += heights[i]
		}
		if hSum <= maxVisibleHeight || offsetIdx == targetCursor {
			break
		}
		offsetIdx++
	}

	currY := y + 3
	for i := offsetIdx; i < totalTasks; i++ {
		th := heights[i]
		if currY+th > y+3+maxVisibleHeight {
			break
		}

		if i == len(tasks) && isAddingNew {
			renderInlineEdit(b, x+1, currY, w-2)
		} else {
			t := tasks[i]
			isSelected := i == cursor && active
			isEditing := isEditingExisting && i == cursor

			if isEditing {
				renderInlineEdit(b, x+1, currY, w-2)
			} else {
				renderTask(t, x+1, currY, w-2, isSelected)
			}
		}

		// Draw minimal separator at the bottom of the allotted height
		sepY := currY + th - 1
		if sepY < y+h-2 && i < totalTasks-1 {
			for j := 2; j < w-2; j++ {
				tb.SetCell(x+j, sepY, '─', colDimFg, colBg)
			}
		}
		currY += th
	}

	totalH := 0
	for _, v := range heights {
		totalH += v
	}
	if totalH > maxVisibleHeight {
		indicator := fmt.Sprintf(" ↕ %d/%d ", cursor+1, len(tasks))
		if isAddingNew {
			indicator = fmt.Sprintf(" ↕ %d/%d ", targetCursor+1, totalTasks)
		}
		drawString(x+1, y+h-3, indicator, w-2, colDimFg, colBg)
	}
}

func renderTask(t Task, x, y, w int, selected bool) {
	titleFg, descFg, barColor := colFg, colDimFg, colBg
	if selected {
		titleFg, descFg, barColor = colSelectedTitle, colSelectedDesc, colSelectedTitle
	}

	titleLines := textWrap(t.Title, w-4)
	if len(titleLines) == 0 {
		titleLines = []string{""}
	}
	currY := y

	for i, line := range titleLines {
		if selected {
			tb.SetCell(x, currY, '▎', barColor, colBg)
		} else {
			tb.SetCell(x, currY, ' ', colFg, colBg)
		}

		prefix := "   "
		if i == 0 {
			prefix = " • "
		}

		drawRichStringFill(x+1, currY, prefix+line, w-1, titleFg, colBg)
		currY++
	}

	if t.Description != "" {
		descLines := textWrap(t.Description, w-4)
		for _, line := range descLines {
			if selected {
				tb.SetCell(x, currY, '▎', barColor, colBg)
			} else {
				tb.SetCell(x, currY, ' ', colFg, colBg)
			}
			drawRichStringFill(x+1, currY, "   "+line, w-1, descFg, colBg)
			currY++
		}
	}
}

func renderInlineEdit(b *Board, x, y, w int) {
	es := b.editState

	titleActive := es.field == FieldTitle
	titleLabelFg := colDimFg
	if titleActive {
		titleLabelFg = colEditBg
	}
	tb.SetCell(x, y, 'T', titleLabelFg, colBg)
	tb.SetCell(x+1, y, '›', titleLabelFg, colBg)

	titleStr := " " + string(es.title)
	titleRunes := []rune(titleStr)
	titleOffset := 0
	if es.field == FieldTitle {
		if es.titleCursor+1 >= w-2 {
			titleOffset = es.titleCursor + 1 - (w - 2) + 1
		}
	}
	if titleOffset > len(titleRunes) {
		titleOffset = len(titleRunes)
	}

	drawStringFill(x+2, y, string(titleRunes[titleOffset:]), w-2, colEditFg, colEditBg)
	if titleActive {
		cx := x + 2 + es.titleCursor + 1 - titleOffset
		if cx < x+w {
			tb.SetCursor(cx, y)
		}
	}

	descActive := es.field == FieldDesc
	descLabelFg := colDimFg
	if descActive {
		descLabelFg = colEditBg
	}
	tb.SetCell(x, y+1, 'D', descLabelFg, colBg)
	tb.SetCell(x+1, y+1, '›', descLabelFg, colBg)

	descStr := " " + string(es.description)
	descRunes := []rune(descStr)
	descOffset := 0
	if es.field == FieldDesc {
		if es.descCursor+1 >= w-2 {
			descOffset = es.descCursor + 1 - (w - 2) + 1
		}
	}
	if descOffset > len(descRunes) {
		descOffset = len(descRunes)
	}

	drawStringFill(x+2, y+1, string(descRunes[descOffset:]), w-2, colEditFg, colEditBg)
	if descActive {
		cx := x + 2 + es.descCursor + 1 - descOffset
		if cx < x+w {
			tb.SetCursor(cx, y+1)
		}
	}
}

func renderStatusBar(b *Board, w, h int) {
	y := h - 1
	// Thin separator line
	for i := 0; i < w; i++ {
		tb.SetCell(i, y-1, '─', colDimFg, colBg)
	}
	var status string
	switch b.mode {
	case ModeEdit:
		status = "  [Tab] switch   [Enter] save   [Esc] cancel"
	default:
		if len(b.filterText) > 0 {
			status = fmt.Sprintf("  [FILTER ACTIVE: %s]  [Esc] clear filter", string(b.filterText))
		} else {
			status = "  [a]dd  [e]dit  [d]el  [x] archive  [H/L] move col  [J/K] move row  [/] filter  [?] help  [q] quit"
		}
	}
	for i := 0; i < w; i++ {
		tb.SetCell(i, y, ' ', colDimFg, colBg)
	}
	if len(b.filterText) > 0 && b.mode != ModeEdit {
		drawString(0, y, status, w, tb.ColorGreen|tb.AttrBold, colBg)
	} else {
		drawString(0, y, status, w, colDimFg, colBg)
	}
}

func renderFilterPrompt(b *Board, w, h int) {
	prompt := " Filter: " + string(b.filterText) + "█ "
	promptRunes := []rune(prompt)
	x := (w - len(promptRunes)) / 2
	y := h / 2
	drawBox(x-1, y-1, len(promptRunes)+2, 3, colActiveBorder, colBg)
	for i, ch := range promptRunes {
		tb.SetCell(x+i, y, ch, colActiveHeader, colBg)
	}
}

func renderConfirmDelete(w, h int) {
	msg := "  Delete this task?  [y] Yes   [n] No  "
	msgRunes := []rune(msg)
	x := (w - len(msgRunes)) / 2
	y := h / 2
	drawBox(x-1, y-1, len(msgRunes)+2, 3, tb.ColorRed, colBg)
	for i, ch := range msgRunes {
		tb.SetCell(x+i, y, ch, tb.ColorRed|tb.AttrBold, colBg)
	}
}

func renderHelp(w, h int) {
	lines := []string{
		"",
		"  ╔═════════════════════════════════════════╗",
		"  ║              KANBAN HELP                ║",
		"  ╠═════════════════════════════════════════╣",
		"  ║  Navigation                             ║",
		"  ║   h / ←        Left column              ║",
		"  ║   l / →        Right column             ║",
		"  ║   j / ↓        Task down                ║",
		"  ║   k / ↑        Task up                  ║",
		"  ║                                         ║",
		"  ║  Actions                                ║",
		"  ║   a            Add task                 ║",
		"  ║   e            Edit task                ║",
		"  ║   E            Export board to Markdown ║",
		"  ║   d            Delete task permanently  ║",
		"  ║   x            Archive task (soft del)  ║",
		"  ║   H            Move task left           ║",
		"  ║   L            Move task right          ║",
		"  ║   J            Move task down (swap)    ║",
		"  ║   K            Move task up (swap)      ║",
		"  ║                                         ║",
		"  ║  Filter & Search                        ║",
		"  ║   /            Quick filter board       ║",
		"  ║   Esc          Clear filter             ║",
		"  ║                                         ║",
		"  ║  Features & Edit                        ║",
		"  ║   #tag         Colors words in Cyan     ║",
		"  ║   Tab          Switch Edit field        ║",
		"  ║   Enter        Save Edit                ║",
		"  ║   Esc          Cancel Edit              ║",
		"  ║                                         ║",
		"  ║   ?            Toggle help              ║",
		"  ║   q            Quit                     ║",
		"  ╚═════════════════════════════════════════╝",
		"",
		"       press any key to close",
	}
	for i, line := range lines {
		y := (h/2 - len(lines)/2) + i
		if y >= 0 && y < h {
			drawString(0, y, line, w, tb.ColorGreen, colBg)
		}
	}
}

func drawBox(x, y, w, h int, fg, bg tb.Attribute) {
	tb.SetCell(x, y, '┌', fg, bg)
	tb.SetCell(x+w-1, y, '┐', fg, bg)
	tb.SetCell(x, y+h-1, '└', fg, bg)
	tb.SetCell(x+w-1, y+h-1, '┘', fg, bg)
	for i := 1; i < w-1; i++ {
		tb.SetCell(x+i, y, '─', fg, bg)
		tb.SetCell(x+i, y+h-1, '─', fg, bg)
	}
	for i := 1; i < h-1; i++ {
		tb.SetCell(x, y+i, '│', fg, bg)
		tb.SetCell(x+w-1, y+i, '│', fg, bg)
	}
	for row := 1; row < h-1; row++ {
		for col := 1; col < w-1; col++ {
			tb.SetCell(x+col, y+row, ' ', fg, bg)
		}
	}
}

func drawString(x, y int, s string, maxW int, fg, bg tb.Attribute) {
	for i, ch := range []rune(s) {
		if i >= maxW {
			break
		}
		tb.SetCell(x+i, y, ch, fg, bg)
	}
}

func drawStringFill(x, y int, s string, maxW int, fg, bg tb.Attribute) {
	runes := []rune(s)
	for i := 0; i < maxW; i++ {
		ch := ' '
		if i < len(runes) {
			ch = runes[i]
		}
		tb.SetCell(x+i, y, ch, fg, bg)
	}
}

func drawRichStringFill(x, y int, s string, maxW int, defaultFg, bg tb.Attribute) {
	runes := []rune(s)
	inTag := false
	for i := 0; i < maxW; i++ {
		ch := ' '
		if i < len(runes) {
			ch = runes[i]
		}

		if ch == '#' {
			inTag = true
		} else if ch == ' ' {
			inTag = false
		}

		color := defaultFg
		if inTag && ch != ' ' {
			color = tb.ColorCyan | tb.AttrBold
		}
		tb.SetCell(x+i, y, ch, color, bg)
	}
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func textWrap(text string, maxLen int) []string {
	if maxLen <= 0 {
		return nil
	}
	var lines []string
	for _, lineStr := range strings.Split(text, "\n") {
		lineRunes := []rune(lineStr)
		if len(lineRunes) == 0 {
			lines = append(lines, "")
			continue
		}
		for len(lineRunes) > 0 {
			chunkSize := maxLen
			if len(lineRunes) < chunkSize {
				chunkSize = len(lineRunes)
			}
			breakPoint := chunkSize
			if chunkSize == maxLen && len(lineRunes) > maxLen {
				lastSpace := -1
				for i := 0; i < chunkSize; i++ {
					if lineRunes[i] == ' ' {
						lastSpace = i
					}
				}
				if lastSpace > 0 {
					breakPoint = lastSpace
				}
			}
			lines = append(lines, string(lineRunes[:breakPoint]))
			lineRunes = lineRunes[breakPoint:]
			for len(lineRunes) > 0 && lineRunes[0] == ' ' {
				lineRunes = lineRunes[1:]
			}
		}
	}
	return lines
}
