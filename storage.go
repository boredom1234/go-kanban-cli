package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

func storagePath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ".kanban.json"
	}
	return filepath.Join(home, ".kanban.json")
}

func loadTasks() ([]Task, error) {
	path := storagePath()
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return []Task{}, nil
	}
	if err != nil {
		return nil, err
	}
	var tasks []Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		return nil, err
	}
	return tasks, nil
}

func saveTasks(tasks []Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(storagePath(), data, 0644)
}

func archiveTaskData(t Task) error {
	home, err := os.UserHomeDir()
	path := ".kanban_archive.json"
	if err == nil {
		path = filepath.Join(home, ".kanban_archive.json")
	}
	var archived []Task
	data, err := os.ReadFile(path)
	if err == nil {
		json.Unmarshal(data, &archived)
	}
	archived = append(archived, t)
	newData, _ := json.MarshalIndent(archived, "", "  ")
	return os.WriteFile(path, newData, 0644)
}

func exportToMarkdown(b *Board) error {
	var sb strings.Builder
	sb.WriteString("# KANBAN BOARD EXPORT\n\n")

	for col := Column(0); col < ColCount; col++ {
		tasks := b.columnTasks(col)
		if len(tasks) == 0 {
			continue
		}

		sb.WriteString("## " + columnNames[col] + "\n")
		prefix := "- [ ] "
		if col == ColInProgress {
			prefix = "- [/] "
		} else if col == ColDone {
			prefix = "- [x] "
		}

		for _, t := range tasks {
			sb.WriteString(prefix + t.Title + "\n")
			if t.Description != "" {
				sb.WriteString("  > " + strings.ReplaceAll(t.Description, "\n", "\n  > ") + "\n")
			}
		}
		sb.WriteString("\n")
	}

	// Get current working directory
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	exportPath := filepath.Join(cwd, "kanban_export.md")
	return os.WriteFile(exportPath, []byte(sb.String()), 0644)
}
