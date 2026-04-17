package main

import "strings"

type Board struct {
	tasks      []Task
	activeCol  Column
	cursors    [ColCount]int
	mode       Mode
	editState  EditState
	confirmDel bool
	showHelp   bool
	filterText []rune
}

type Mode int

const (
	ModeNormal Mode = iota
	ModeEdit
	ModeConfirmDelete
	ModeFilter
)

type EditField int

const (
	FieldTitle EditField = iota
	FieldDesc
)

type EditState struct {
	isNew       bool
	taskID      string // for edit mode
	title       []rune
	description []rune
	field       EditField
	titleCursor int
	descCursor  int
}

func newBoard(tasks []Task) *Board {
	return &Board{tasks: tasks}
}

func (b *Board) columnTasks(col Column) []Task {
	var out []Task
	filterStr := strings.ToLower(string(b.filterText))
	for _, t := range b.tasks {
		if t.Column == columnKeys[col] {
			if filterStr != "" {
				if !strings.Contains(strings.ToLower(t.Title), filterStr) &&
					!strings.Contains(strings.ToLower(t.Description), filterStr) {
					continue
				}
			}
			out = append(out, t)
		}
	}
	return out
}

func (b *Board) currentTask() (Task, bool) {
	tasks := b.columnTasks(b.activeCol)
	cur := b.cursors[b.activeCol]
	if len(tasks) == 0 || cur >= len(tasks) {
		return Task{}, false
	}
	return tasks[cur], true
}

func (b *Board) findTaskIndex(id string) int {
	for i, t := range b.tasks {
		if t.ID == id {
			return i
		}
	}
	return -1
}

func (b *Board) moveTaskUp() {
	t, ok := b.currentTask()
	if !ok {
		return
	}
	tasks := b.columnTasks(b.activeCol)
	cur := b.cursors[b.activeCol]
	if cur <= 0 {
		return
	}
	tAbove := tasks[cur-1]

	idx1 := b.findTaskIndex(t.ID)
	idx2 := b.findTaskIndex(tAbove.ID)

	if idx1 != -1 && idx2 != -1 {
		b.tasks[idx1], b.tasks[idx2] = b.tasks[idx2], b.tasks[idx1]
		b.cursors[b.activeCol]--
	}
}

func (b *Board) moveTaskDown() {
	t, ok := b.currentTask()
	if !ok {
		return
	}
	tasks := b.columnTasks(b.activeCol)
	cur := b.cursors[b.activeCol]
	if cur >= len(tasks)-1 {
		return
	}
	tBelow := tasks[cur+1]

	idx1 := b.findTaskIndex(t.ID)
	idx2 := b.findTaskIndex(tBelow.ID)

	if idx1 != -1 && idx2 != -1 {
		b.tasks[idx1], b.tasks[idx2] = b.tasks[idx2], b.tasks[idx1]
		b.cursors[b.activeCol]++
	}
}

func (b *Board) clampCursor(col Column) {
	tasks := b.columnTasks(col)
	if b.cursors[col] >= len(tasks) {
		b.cursors[col] = len(tasks) - 1
	}
	if b.cursors[col] < 0 {
		b.cursors[col] = 0
	}
}

func (b *Board) moveTaskLeft() {
	if b.activeCol == ColBacklog {
		return
	}
	t, ok := b.currentTask()
	if !ok {
		return
	}
	srcCol := b.activeCol
	newCol := b.activeCol - 1
	b.updateTaskColumn(t.ID, newCol)
	b.clampCursor(srcCol)
	// Move active column and cursor to follow the task
	b.activeCol = newCol
	destTasks := b.columnTasks(newCol)
	b.cursors[newCol] = len(destTasks) - 1
}

func (b *Board) moveTaskRight() {
	if b.activeCol == ColDone {
		return
	}
	t, ok := b.currentTask()
	if !ok {
		return
	}
	srcCol := b.activeCol
	newCol := b.activeCol + 1
	b.updateTaskColumn(t.ID, newCol)
	b.clampCursor(srcCol)
	// Move active column and cursor to follow the task
	b.activeCol = newCol
	destTasks := b.columnTasks(newCol)
	b.cursors[newCol] = len(destTasks) - 1
}

func (b *Board) updateTaskColumn(id string, col Column) {
	for i, t := range b.tasks {
		if t.ID == id {
			t.Column = columnKeys[col]
			copy(b.tasks[i:], b.tasks[i+1:])
			b.tasks[len(b.tasks)-1] = t
			return
		}
	}
}

func (b *Board) deleteTask(id string) {
	var out []Task
	for _, t := range b.tasks {
		if t.ID != id {
			out = append(out, t)
		}
	}
	b.tasks = out
}

func (b *Board) archiveCurrentTask() {
	if t, ok := b.currentTask(); ok {
		archiveTaskData(t)
		b.deleteTask(t.ID)
	}
}

func (b *Board) exportMarkdown() {
	exportToMarkdown(b)
}

func (b *Board) startAdd() {
	b.mode = ModeEdit
	b.editState = EditState{
		isNew: true,
		field: FieldTitle,
	}
}

func (b *Board) startEdit() {
	t, ok := b.currentTask()
	if !ok {
		return
	}
	b.mode = ModeEdit
	b.editState = EditState{
		isNew:       false,
		taskID:      t.ID,
		title:       []rune(t.Title),
		description: []rune(t.Description),
		field:       FieldTitle,
		titleCursor: len([]rune(t.Title)),
		descCursor:  len([]rune(t.Description)),
	}
}

func (b *Board) confirmEdit() {
	title := string(b.editState.title)
	if title == "" {
		b.mode = ModeNormal
		return
	}
	desc := string(b.editState.description)
	if b.editState.isNew {
		t := newTask(title, desc, b.activeCol)
		b.tasks = append(b.tasks, t)
		b.cursors[b.activeCol] = len(b.columnTasks(b.activeCol)) - 1
	} else {
		for i, t := range b.tasks {
			if t.ID == b.editState.taskID {
				b.tasks[i].Title = title
				b.tasks[i].Description = desc
				break
			}
		}
	}
	b.mode = ModeNormal
}

func (b *Board) cancelEdit() {
	b.mode = ModeNormal
}
