package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		printHelp()
		return
	}

	switch args[0] {
	case "list":
		if err := cmdList(args[1:]); err != nil {
			fmt.Println(os.Stderr, "error:", err)
			os.Exit(1)
		}
	case "help":
		printHelp()
	case "add":
		if err := cmdAdd(args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	case "done":
		if err := cmdDone(args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	case "rm":
		if err := cmdRm(args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	case "serve":
		if err := cmdServe(); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "unknown command:", args[0])
		printHelp()
		os.Exit(1)
	}
}

func cmdList(args []string) error {
	showAll := false
	showDoneOnly := false

	for _, a := range args {
		switch a {
		case "--all":
			showAll = true
		case "--done":
			showDoneOnly = true
		default:
			return fmt.Errorf("неизвестный флаг для list: %s", a)
		}
	}

	if showAll && showDoneOnly {
		return fmt.Errorf("нельзя использовать вместе --all и --done")
	}

	tasks, err := loadTasks()
	if err != nil {
		return err
	}

	printed := 0

	for _, t := range tasks {
		// фильтрация
		if showDoneOnly {
			if !t.Done {
				continue
			}
		} else if !showAll {
			// по умолчанию показываем только невыполненные
			if t.Done {
				continue
			}
		}

		status := " "
		if t.Done {
			status = "x"
		}
		fmt.Printf("%d [%s] %s\n", t.ID, status, t.Text)
		printed++
	}

	if printed == 0 {
		if showDoneOnly {
			fmt.Println("Нет выполненных задач.")
		} else if showAll {
			fmt.Println("Список задач пуст.")
		} else {
			fmt.Println("Нет активных задач. Добавь: todo add ...")
		}
	}

	return nil
}

func printHelp() {
	fmt.Println("TODO CLI")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  list [--all|--done]  показать задачи")
	fmt.Println(" help          справка")
	fmt.Println(" add \"text\"          добавить задачу")
	fmt.Println(" done <id>          отметить выполненной")
	fmt.Println(" rm<id>          удалить")
	fmt.Println(" serve          запустить HTTP API на :8080")

}

func cmdAdd(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("не указан текст задачи")
	}

	text := strings.Join(args, " ")
	tasks, err := loadTasks()
	if err != nil {
		return err
	}

	nextID := 1
	for _, t := range tasks {
		if t.ID >= nextID {
			nextID = t.ID + 1
		}
	}

	task := Task{
		ID:        nextID,
		Text:      text,
		Done:      false,
		CreatedAt: time.Now(),
	}

	tasks = append(tasks, task)

	if err := saveTasks(tasks); err != nil {
		return err
	}

	fmt.Printf("Добавлена задача #%d\n", task.ID)
	return nil
}

func cmdDone(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("не указан id задачи")
	}

	id, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("id должен бысть числом: %w", err)
	}

	tasks, err := loadTasks()
	if err != nil {
		return err
	}

	found := false
	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Done = true
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("задача с id=%d не найдена", id)
	}

	if err := saveTasks(tasks); err != nil {
		return err
	}

	fmt.Printf("Задача #%d отмечена выполненной\n", id)
	return nil
}

func cmdRm(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("не указан id задачи")
	}

	id, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("id должен быть числом: %w", err)
	}

	tasks, err := loadTasks()
	if err != nil {
		return err
	}

	newTasks := make([]Task, 0, len(tasks))
	removed := false

	for _, t := range tasks {
		if t.ID == id {
			removed = true
			continue
		}
		newTasks = append(newTasks, t)
	}

	if !removed {
		return fmt.Errorf("задача с id=%d не найдена", id)
	}

	if err := saveTasks(newTasks); err != nil {
		return err
	}

	fmt.Printf("Задача #%d удалена \n", id)
	return nil
}
