package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"aizen/internal/llm"
	"aizen/internal/projects"
	"aizen/internal/rag"
	"aizen/internal/session"
	"aizen/internal/store"
	"github.com/spf13/cobra"
)

var (
	chatProject string
	chatID      string
)

var chatCmd = &cobra.Command{
	Use:   "chat",
	Short: "Interactive session with editable history (/edit replays from a past message)",
	RunE: func(cmd *cobra.Command, args []string) error {
		id := chatID
		if id == "" {
			id = "session"
		}
		s := session.New(id)
		c := llmClient(modelEnabled())

		fmt.Println("aizen chat — type a message; /help for commands, /quit to exit.")
		in := bufio.NewScanner(os.Stdin)
		in.Buffer(make([]byte, 64*1024), 1024*1024)
		fmt.Print("> ")
		for in.Scan() {
			line := strings.TrimRight(in.Text(), "\r\n")
			if strings.HasPrefix(line, "/") {
				if quit := handleSlash(s, line); quit {
					return nil
				}
				fmt.Print("> ")
				continue
			}
			if strings.TrimSpace(line) == "" {
				fmt.Print("> ")
				continue
			}
			s.Append("user", line)
			replyToLast(c, s)
			fmt.Print("> ")
		}
		return nil
	},
}

// replyToLast queries the model for the current last user turn and appends the answer.
func replyToLast(c *llm.Client, s *session.Session) {
	idx := s.LastUserIndex()
	if idx < 0 {
		return
	}
	question := s.Turns[idx].Text
	if !modelEnabled() {
		fmt.Println("[--no-model] (no reply generated)")
		return
	}
	var answer string
	var err error
	if chatProject != "" {
		answer, err = ragAnswer(c, chatProject, question)
	} else {
		answer, err = c.Chat(context.Background(), "You are a concise local assistant.", question)
	}
	if err != nil {
		fmt.Println("(model error:", err, ")")
		return
	}
	s.Append("assistant", answer)
	fmt.Println(answer)
}

func ragAnswer(c *llm.Client, project, question string) (string, error) {
	proj, err := projects.Resolve(project)
	if err != nil {
		return "", err
	}
	db, err := store.Open(proj.IndexPath)
	if err != nil {
		return "", err
	}
	defer db.Close()
	hits, err := rag.Recall(context.Background(), db, c, question, 8)
	if err != nil {
		return "", err
	}
	var ctxBuf strings.Builder
	for _, h := range hits {
		ctxBuf.WriteString("[" + h.Source + "]\n" + h.Text + "\n\n")
	}
	return c.Chat(context.Background(), "Answer using the context; cite [source].", "Context:\n"+ctxBuf.String()+"\nQ: "+question)
}

// handleSlash processes a /command; returns true to quit.
func handleSlash(s *session.Session, line string) bool {
	fields := strings.Fields(line)
	switch fields[0] {
	case "/quit", "/q", "/exit":
		return true
	case "/help":
		fmt.Println("/history  /edit <n> <text>  /save [path]  /load <path>  /quit")
	case "/history":
		for i, t := range s.Turns {
			fmt.Printf("  [%d] %s: %s\n", i, t.Role, t.Text)
		}
	case "/edit":
		if len(fields) < 3 {
			fmt.Println("usage: /edit <n> <new text>")
			break
		}
		n, err := strconv.Atoi(fields[1])
		if err != nil {
			fmt.Println("bad index:", fields[1])
			break
		}
		newText := strings.TrimSpace(strings.SplitN(line, fields[1], 2)[1])
		if err := s.EditAt(n, newText); err != nil {
			fmt.Println("edit failed:", err)
			break
		}
		fmt.Printf("edited turn %d; %d later turn(s) dropped — replaying.\n", n, 0)
		c := llmClient(modelEnabled())
		replyToLast(c, s)
	case "/save":
		path := sessionPath(s.ID)
		if len(fields) > 1 {
			path = fields[1]
		}
		if err := s.Save(path); err != nil {
			fmt.Println("save failed:", err)
		} else {
			fmt.Println("saved", path)
		}
	case "/load":
		if len(fields) < 2 {
			fmt.Println("usage: /load <path>")
			break
		}
		loaded, err := session.Load(fields[1])
		if err != nil {
			fmt.Println("load failed:", err)
			break
		}
		*s = *loaded
		fmt.Printf("loaded %s (%d turns)\n", fields[1], len(s.Turns))
	default:
		fmt.Println("unknown command; /help")
	}
	return false
}

func sessionPath(id string) string {
	return filepath.Join(aizenHome(), "sessions", id+".json")
}

func init() {
	chatCmd.Flags().StringVar(&chatProject, "project", "", "retrieve from this project's index per message")
	chatCmd.Flags().StringVar(&chatID, "id", "", "session id (file name under ~/aizen/sessions)")
	rootCmd.AddCommand(chatCmd)
}
