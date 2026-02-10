package main

import (
	"fmt"
	"time"
)

func addTask(description string) error {
	tasks, err := loadTasks()
	if err != nil {
		return err
	}

	newTask := Task{
		ID:          getNextID(tasks),
		Description: description,
		Status:      StatusTodo,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	tasks.Tasks = append(tasks.Tasks, newTask)

	err = saveTasks(tasks)
	if err != nil {
		return err
	}

	fmt.Printf("Task added successfully (ID: %d)\n", newTask.ID)
	return nil
}

func updateTask(id int, description string) error {
	tasks, err := loadTasks()
	if err != nil {
		return err
	}

	task := findTask(tasks, id)
	if task == nil {
		return fmt.Errorf("task with ID %d not found", id)
	}

	task.Description = description
	task.UpdatedAt = time.Now()

	err = saveTasks(tasks)
	if err != nil {
		return err
	}

	fmt.Printf("Task %d updated successfully\n", id)
	return nil
}

func deleteTask(id int) error {
	tasks, err := loadTasks()
	if err != nil {
		return err
	}

	task := findTask(tasks, id)
	if task == nil {
		return fmt.Errorf("task with ID %d not found", id)
	}

	for i, t := range tasks.Tasks {
		if t.ID == id {
			tasks.Tasks = append(tasks.Tasks[:i], tasks.Tasks[i+1:]...)
			break
		}
	}

	err = saveTasks(tasks)
	if err != nil {
		return err
	}

	fmt.Printf("Task %d deleted successfully\n", id)
	return nil
}

func markTaskStatus(id int, status string) error {
	tasks, err := loadTasks()
	if err != nil {
		return err
	}

	task := findTask(tasks, id)
	if task == nil {
		return fmt.Errorf("task with ID %d not found", id)
	}

	task.Status = status
	task.UpdatedAt = time.Now()

	err = saveTasks(tasks)
	if err != nil {
		return err
	}

	fmt.Printf("Task %d marked as %s\n", id, status)
	return nil
}

func listTasks(statusFilter string) error {
	tasks, err := loadTasks()
	if err != nil {
		return err
	}

	if len(tasks.Tasks) == 0 {
		fmt.Println("No tasks found")
		return nil
	}

	filtered := tasks.Tasks
	if statusFilter != "" {
		filtered = []Task{}
		for _, task := range tasks.Tasks {
			if task.Status == statusFilter {
				filtered = append(filtered, task)
			}
		}
		if len(filtered) == 0 {
			fmt.Printf("No tasks found with status: %s\n", statusFilter)
			return nil
		}
	}

	fmt.Println("\nTasks:")
	fmt.Println("------")
	for _, task := range filtered {
		fmt.Printf("ID: %d\n", task.ID)
		fmt.Printf("Description: %s\n", task.Description)
		fmt.Printf("Status: %s\n", task.Status)
		fmt.Printf("Created: %s\n", task.CreatedAt.Format("2006-01-02 15:04:05"))
		fmt.Printf("Updated: %s\n", task.UpdatedAt.Format("2006-01-02 15:04:05"))
		fmt.Println("------")
	}

	return nil
}
