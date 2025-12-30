package main

import (
	"fmt"
	"os"
)

type Task struct {
	ID       int
	Name     string
	Priority string
	Done     bool
}

var tasks []Task

func NewTask(ID int, Name string, Priority string, Done bool) Task{
	t := Task{
		ID:       ID,
		Name:     Name,
		Priority: Priority,
		Done:     Done,
	}
	return t
}

func list() {
	fmt.Println("Here is the list of all your tasks")
	fmt.Println()
	for i := range tasks {
		fmt.Println(tasks[i].ID, ":", tasks[i].Name, "has priority:", tasks[i].Priority, "and is it done:", tasks[i].Done)
	}
}

func add() {
	priority := "L"
	if len(os.Args) == 4 {
		priority = os.Args[3]
	}
	id := len(tasks) + 1
	t := NewTask(id, os.Args[2], priority, false)
	tasks = append(tasks, t)
	fmt.Printf("New task added: %s (ID: %d)\n", t.Name, t.ID)
}

func main() {
	if len(os.Args) == 1 {
		fmt.Println("Godo is a to do list in Go")
		fmt.Println()
		fmt.Println("Usage:")
		fmt.Println()
		fmt.Println("  godo <command> [arguments]")
		fmt.Println()
		fmt.Println("The commands are:")
		fmt.Println()
		format := "  %-35s %s\n"
		fmt.Printf(format, "list", "list all the elements of the to do list")
		fmt.Printf(format, "execute [i]", "set task [i] as executed")
		fmt.Printf(format, "remove [i]", "remove [i] element")
		fmt.Printf(format, "add [name] [priority]", "add a new to do element")
		fmt.Printf(format, "", "priority: Low[L] Medium[M] High[H] Critical[C]")
		fmt.Println()
		return
	}

	comand := os.Args[1]
	switch comand {
	case "list":
		fmt.Println("Not implemented")
	case "add":
		add()
		list()
	case "execute":
		fmt.Println("Not implemented")
	case "remove":
		fmt.Println("Not implemented")
	default:
		fmt.Println("Unknown command ", comand)
	}
}
