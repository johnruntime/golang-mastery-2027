package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

type Task struct {
	Title string `json:"title"`
	Done  bool   `json:"done"`
	Note  string `json:"note,omitempty"`
}

func run() error {
	dir, err := os.MkdirTemp("", "tasks")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "tasks.json")

	data, err := json.MarshalIndent([]Task{{Title: "learn Go", Done: true}, {Title: "ship it"}}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return err
	}

	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	var tasks []Task
	if err := json.NewDecoder(f).Decode(&tasks); err != nil {
		return fmt.Errorf("decode tasks: %w", err)
	}
	for _, t := range tasks {
		fmt.Println(t.Title, t.Done)
	}

	lines := bufio.NewScanner(strings.NewReader("one\ntwo\n"))
	for lines.Scan() {
		fmt.Println("line:", lines.Text())
	}
	return lines.Err()
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
