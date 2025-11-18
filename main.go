package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Todo struct {
	ID    int
	Title string
	Done  bool
}

var todos []Todo
var nextID = 1

func main() {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n==== TODO APP ====")
		fmt.Println("1) List todos")
		fmt.Println("2) Add todo")
		fmt.Println("3) Mark todo as done")
		fmt.Println("4) Delete todo")
		fmt.Println("5) Exit")
		fmt.Print("Choose an option: ")

		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		switch input {
		case "1":
			listTodos()
		case "2":
			addTodo(reader)
		case "3":
			markTodoDone(reader)
		case "4":
			deleteTodo(reader)
		case "5":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid option, try again.")
		}
	}
}

func listTodos() {
	if len(todos) == 0 {
		fmt.Println("No todos yet.")
		return
	}

	fmt.Println("\nYour todos:")
	for _, t := range todos {
		status := " "
		if t.Done {
			status = "x"
		}
		fmt.Printf("[%s] %d: %s\n", status, t.ID, t.Title)
	}
}

func addTodo(reader *bufio.Reader) {
	fmt.Print("Enter todo title: ")
	title, _ := reader.ReadString('\n')
	title = strings.TrimSpace(title)

	if title == "" {
		fmt.Println("Title cannot be empty.")
		return
	}

	todo := Todo{
		ID:    nextID,
		Title: title,
		Done:  false,
	}
	nextID++
	todos = append(todos, todo)

	fmt.Println("Todo added.")
}

func markTodoDone(reader *bufio.Reader) {
	if len(todos) == 0 {
		fmt.Println("No todos to mark.")
		return
	}

	fmt.Print("Enter ID of todo to mark as done: ")
	idStr, _ := reader.ReadString('\n')
	idStr = strings.TrimSpace(idStr)

	id, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Println("Invalid ID.")
		return
	}

	for i := range todos {
		if todos[i].ID == id {
			todos[i].Done = true
			fmt.Println("Todo marked as done.")
			return
		}
	}

	fmt.Println("Todo with that ID not found.")
}

func deleteTodo(reader *bufio.Reader) {
	if len(todos) == 0 {
		fmt.Println("No todos to delete.")
		return
	}

	fmt.Print("Enter ID of todo to delete: ")
	idStr, _ := reader.ReadString('\n')
	idStr = strings.TrimSpace(idStr)

	id, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Println("Invalid ID.")
		return
	}

	for i := range todos {
		if todos[i].ID == id {
			todos = append(todos[:i], todos[i+1:]...)
			fmt.Println("Todo deleted.")
			return
		}
	}

	fmt.Println("Todo with that ID not found.")
}
