package builtin

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/google/uuid"
)

type noteInput struct {
	Action  string `json:"action" jsonschema:"description=Action to perform: create, list, read, or delete"`
	Title   string `json:"title" jsonschema:"description=Note title (required for create, read, delete)"`
	Content string `json:"content" jsonschema:"description=Note content in markdown format (required for create)"`
}

type note struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type noteOutput struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Note    *note  `json:"note,omitempty"`
	Notes   []note `json:"notes,omitempty"`
	Error   string `json:"error,omitempty"`
}

var notesDir string

func init() {
	notesDir = "./notes"
	os.MkdirAll(notesDir, 0755)
}

func newNoteTool() tool.BaseTool {
	return NewNoteTool()
}

func NewNoteTool() tool.BaseTool {
	t, err := utils.InferOptionableTool(
		"note_manager",
		"Manage personal notes. Supports creating, listing, reading, and deleting notes. Notes are stored in markdown format.",
		func(ctx context.Context, input *noteInput, opts ...tool.Option) (output string, err error) {
			log.Printf("Note action: %s, title: %s", input.Action, input.Title)

			switch input.Action {
			case "create":
				return createNote(input.Title, input.Content)
			case "list":
				return listNotes()
			case "read":
				return readNote(input.Title)
			case "delete":
				return deleteNote(input.Title)
			default:
				out := noteOutput{Success: false, Error: fmt.Sprintf("unknown action: %s", input.Action)}
				b, _ := json.Marshal(out)
				return string(b), nil
			}
		})
	if err != nil {
		panic(err)
	}
	return t
}

func createNote(title, content string) (string, error) {
	if title == "" {
		out := noteOutput{Success: false, Error: "title is required"}
		b, _ := json.Marshal(out)
		return string(b), nil
	}

	id := uuid.New().String()
	now := time.Now().Format(time.RFC3339)
	filename := filepath.Join(notesDir, sanitizeFileName(title)+".md")

	noteContent := fmt.Sprintf("---\nid: %s\ntitle: %s\ncreated_at: %s\nupdated_at: %s\n---\n\n%s", id, title, now, now, content)

	if err := os.WriteFile(filename, []byte(noteContent), 0644); err != nil {
		return "", fmt.Errorf("failed to save note: %w", err)
	}

	n := note{
		ID:        id,
		Title:     title,
		Content:   content,
		CreatedAt: now,
		UpdatedAt: now,
	}
	out := noteOutput{Success: true, Message: "note created", Note: &n}
	b, _ := json.Marshal(out)
	log.Printf("Note created: %s", title)
	return string(b), nil
}

func listNotes() (string, error) {
	entries, err := os.ReadDir(notesDir)
	if err != nil {
		return "", fmt.Errorf("failed to list notes: %w", err)
	}

	var notes []note
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		title := strings.TrimSuffix(entry.Name(), ".md")
		info, _ := entry.Info()
		notes = append(notes, note{
			Title:     title,
			CreatedAt: info.ModTime().Format(time.RFC3339),
		})
	}

	out := noteOutput{Success: true, Notes: notes, Message: fmt.Sprintf("found %d notes", len(notes))}
	b, _ := json.Marshal(out)
	return string(b), nil
}

func readNote(title string) (string, error) {
	if title == "" {
		out := noteOutput{Success: false, Error: "title is required"}
		b, _ := json.Marshal(out)
		return string(b), nil
	}

	filename := filepath.Join(notesDir, sanitizeFileName(title)+".md")
	data, err := os.ReadFile(filename)
	if err != nil {
		if os.IsNotExist(err) {
			out := noteOutput{Success: false, Error: fmt.Sprintf("note '%s' not found", title)}
			b, _ := json.Marshal(out)
			return string(b), nil
		}
		return "", fmt.Errorf("failed to read note: %w", err)
	}

	out := noteOutput{Success: true, Message: string(data)}
	b, _ := json.Marshal(out)
	return string(b), nil
}

func deleteNote(title string) (string, error) {
	if title == "" {
		out := noteOutput{Success: false, Error: "title is required"}
		b, _ := json.Marshal(out)
		return string(b), nil
	}

	filename := filepath.Join(notesDir, sanitizeFileName(title)+".md")
	if err := os.Remove(filename); err != nil {
		if os.IsNotExist(err) {
			out := noteOutput{Success: false, Error: fmt.Sprintf("note '%s' not found", title)}
			b, _ := json.Marshal(out)
			return string(b), nil
		}
		return "", fmt.Errorf("failed to delete note: %w", err)
	}

	out := noteOutput{Success: true, Message: fmt.Sprintf("note '%s' deleted", title)}
	b, _ := json.Marshal(out)
	return string(b), nil
}

func sanitizeFileName(name string) string {
	r := strings.NewReplacer(
		" ", "_",
		"/", "_",
		"\\", "_",
		":", "_",
		"*", "_",
		"?", "_",
		"\"", "_",
		"<", "_",
		">", "_",
		"|", "_",
	)
	return r.Replace(name)
}
