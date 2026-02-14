package main

import (
	"encoding/json"
	"os"
)

const db = "tasks.json"

func loadTasks() (*Tasks, error) {
	data, err := os.ReadFile(db)
	if err != nil {
		if os.IsNotExist(err) {
			return &Tasks{Tasks: []Task{}}, nil
		}
		return nil, err
	}

	var tasks Tasks
	if len(data) == 0 {
		return &Tasks{Tasks: []Task{}}, nil
	}
	//  json to struct
	err = json.Unmarshal(data, &tasks)
	if err != nil {
		return nil, err
	}

	return &tasks, nil
}

func saveTasks(tasks *Tasks) error {

	// struct to json (data, prefix, ident)
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(db, data, 0644)
}

func getNextID(tasks *Tasks) int {
	maxID := 0
	for _, task := range tasks.Tasks {
		if task.ID > maxID {
			maxID = task.ID
		}
	}
	return maxID + 1
}

func findTask(tasks *Tasks, id int) *Task {
	for i := range tasks.Tasks {
		if tasks.Tasks[i].ID == id {
			return &tasks.Tasks[i]
		}
	}
	return nil
}
