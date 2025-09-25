package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/daveclydesdale/todo/internal/todo"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}
	cmd := os.Args[1]

	// Allow overriding the data file via env or a global -file flag.
	// (To keep parsing simple for beginners, we prefer the env var for global config.)
	path := os.Getenv("TODO_FILE")
	if path == "" {
		var err error
		path, err = todo.DefaultPath()
		if err != nil {
			fmt.Fprintln(os.Stderr, "config path:", err)
			os.Exit(1)
		}
	} else {
		_ = os.MkdirAll(filepath.Dir(path), 0o755)
	}

	store := todo.Store{Path: path}
	greetings := []string{
		"Hello, world!",      // English
		"Hola, mundo!",       // Spanish
		"Bonjour, le monde!", // French
		"Hallo, Welt!",       // German
		"Ciao, mondo!",       // Italian
	}

	switch cmd {
	case "hello":
		helloCmd := flag.NewFlagSet("hello", flag.ExitOnError)
		list := helloCmd.Bool("list", false, "list available languages")
		_ = helloCmd.Parse(os.Args[2:])
		if *list {
			for i, g := range greetings {
				fmt.Printf("%d: %s\n", i, g)
			}
			return
		}
		if helloCmd.NArg() != 1 {
			fmt.Println(greetings[0])
		} else {
			i, err := strconv.Atoi(helloCmd.Arg(0))
			if err != nil {
				fmt.Fprintln(os.Stderr, "invalid language index")
				os.Exit(1)
			}
			fmt.Println(greetings[i])
		}
	case "show path":
		fmt.Println(store.Path)
	case "count":
		items, err := store.List(true)
		if err != nil {
			fmt.Fprintln(os.Stderr, "list:", err)
			os.Exit(1)
		}
		pending := 0
		for _, t := range items {
			if !t.Done {
				pending++
			}
		}
		complete := len(items) - pending
		fmt.Printf("You have %d tasks (%d complete, %d pending)\n", len(items), complete, pending)
	case "add":
		addCmd := flag.NewFlagSet("add", flag.ExitOnError)
		_ = addCmd.Parse(os.Args[2:])
		if addCmd.NArg() == 0 {
			fmt.Fprintln(os.Stderr, "usage: todo add <task text>")
			os.Exit(1)
		}
		title := strings.Join(addCmd.Args(), " ")
		t, err := store.Add(title)
		if err != nil {
			fmt.Fprintln(os.Stderr, "add:", err)
			os.Exit(1)
		}
		fmt.Printf("added %d: %s\n", t.ID, t.Title)

	case "list":
		listCmd := flag.NewFlagSet("list", flag.ExitOnError)
		all := listCmd.Bool("all", false, "include completed tasks")
		_ = listCmd.Parse(os.Args[2:])
		items, err := store.List(*all)
		if err != nil {
			fmt.Fprintln(os.Stderr, "list:", err)
			os.Exit(1)
		}
		if len(items) == 0 {
			if *all {
				fmt.Println("no tasks")
			} else {
				fmt.Println("no pending tasks")
			}
			return
		}
		for _, t := range items {
			status := " "
			if t.Done {
				status = "x"
			}
			fmt.Printf("[%s] %3d  %s\n", status, t.ID, t.Title)
		}

	case "done":
		doneCmd := flag.NewFlagSet("done", flag.ExitOnError)
		_ = doneCmd.Parse(os.Args[2:])
		if doneCmd.NArg() != 1 {
			fmt.Fprintln(os.Stderr, "usage: todo done <id>")
			os.Exit(1)
		}
		id, err := strconv.Atoi(doneCmd.Arg(0))
		if err != nil {
			fmt.Fprintln(os.Stderr, "id must be a number")
			os.Exit(1)
		}
		t, err := store.SetDone(id, true)
		if err != nil {
			fmt.Fprintln(os.Stderr, "done:", err)
			os.Exit(1)
		}
		fmt.Printf("completed %d: %s\n", t.ID, t.Title)

	case "undone":
		undoneCmd := flag.NewFlagSet("undone", flag.ExitOnError)
		_ = undoneCmd.Parse(os.Args[2:])
		if undoneCmd.NArg() != 1 {
			fmt.Fprintln(os.Stderr, "usage: todo undone <id>")
			os.Exit(1)
		}
		id, err := strconv.Atoi(undoneCmd.Arg(0))
		if err != nil {
			fmt.Fprintln(os.Stderr, "id must be a number")
			os.Exit(1)
		}
		t, err := store.SetDone(id, false)
		if err != nil {
			fmt.Fprintln(os.Stderr, "undone:", err)
			os.Exit(1)
		}
		fmt.Printf("reopened %d: %s\n", t.ID, t.Title)

	case "rm", "del", "delete":
		rmCmd := flag.NewFlagSet("rm", flag.ExitOnError)
		_ = rmCmd.Parse(os.Args[2:])
		if rmCmd.NArg() != 1 {
			fmt.Fprintln(os.Stderr, "usage: todo rm <id>")
			os.Exit(1)
		}
		id, err := strconv.Atoi(rmCmd.Arg(0))
		if err != nil {
			fmt.Fprintln(os.Stderr, "id must be a number")
			os.Exit(1)
		}
		ok, err := store.Delete(id)
		if err != nil {
			fmt.Fprintln(os.Stderr, "rm:", err)
			os.Exit(1)
		}
		if ok {
			fmt.Printf("deleted %d\n", id)
		}

	case "clear":
		clearCmd := flag.NewFlagSet("clear", flag.ExitOnError)
		_ = clearCmd.Parse(os.Args[2:])
		n, err := store.ClearCompleted()
		if err != nil {
			fmt.Fprintln(os.Stderr, "clear:", err)
			os.Exit(1)
		}
		fmt.Printf("removed %d completed task(s)\n", n)

	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", cmd)
		usage()
		os.Exit(1)
	}
}

func usage() {
	fmt.Print(`todo - a tiny CLI task manager

Usage:
  todo hello 			   	   print a greeting	
  todo hello <lang>            greet in a specific language
  todo hello -list             list available languages
  todo show path               show the tasks file path
  todo add <task text>         add a new task
  todo list [-all]             list tasks (pending by default)
  todo done <id>               mark a task complete
  todo undone <id>             mark a task as not done
  todo rm <id>                 delete a task
  todo clear                   delete all completed tasks

Environment:
  TODO_FILE    override the tasks file path

Examples:
  todo add "buy milk"
  todo list
  todo done 3
  TODO_FILE=./tasks.json todo list -all
`)
}
