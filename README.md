# Terminal Kanban Board

A minimal, keyboard-driven terminal Kanban board built in Go using `termbox-go`.

## Setup & Build

```bash
# 1. Clone / copy the project into a directory
cd kanban

# 2. Fetch dependencies
go mod tidy

# 3. Build
go build -o kanban .

# 4. Run
./kanban
```

Or run directly without building:
```bash
go run .
```

## Data

Tasks are stored in `~/.kanban.json`. Created automatically on first use.

## Keybindings

### Navigation
| Key | Action |
|---|---|
| `h` / `←` | Move focus to left column |
| `l` / `→` | Move focus to right column |
| `j` / `↓` | Move cursor down |
| `k` / `↑` | Move cursor up |

### Task Actions
| Key | Action |
|---|---|
| `a` | Add new task in focused column |
| `e` | Edit selected task |
| `d` | Delete selected task (with confirmation) |
| `H` | Move selected task to left column |
| `L` | Move selected task to right column |
| `J` | Move selected task down (swap) |
| `K` | Move selected task up (swap) |

### Edit Mode
| Key | Action |
|---|---|
| `Tab` | Switch between Title and Description fields |
| `Enter` | Confirm and save |
| `Esc` | Cancel |
| `←` / `→` | Move cursor within field |
| `Backspace` | Delete character |

### General
| Key | Action |
|---|---|
| `/` | Quick filter subset of tasks |
| `?` | Toggle help overlay |
| `Esc`| Clear filter (if active) |
| `q` | Quit |

## Project Structure

```
kanban/
├── main.go       # Entry point, event loop
├── board.go      # Board state, column logic, edit state
├── task.go       # Task struct, column constants
├── render.go     # All termbox drawing (columns, tasks, overlays)
├── input.go      # Keybinding handler, inline edit logic
├── storage.go    # JSON load/save to ~/.kanban.json
└── go.mod
```
