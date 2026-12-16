package api

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/Unych/TODO-project/pkg/db"
)

func taskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		getTaskHandler(w, r)
	case http.MethodPost:
		addTaskHandler(w, r)
	case http.MethodPut:
		updateTaskHandler(w, r)
	case http.MethodDelete:
		deleteTaskHandler(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func validateTask(task *db.Task) error {
	if task.Title == "" {
		return fmt.Errorf("title is required")
	}
	now := time.Now()
	today := now.Format(db.DateFormat)
	if task.Date == "" {
		task.Date = today
	}
	if _, err := time.Parse(db.DateFormat, task.Date); err != nil {
		return fmt.Errorf("invalid date")
	}
	if task.Repeat != "" {
		next, err := NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return err
		}
		if task.Date < today {
			task.Date = next
		}
	} else if task.Date < today {
		task.Date = today
	}
	return nil
}

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	if !readJSON(w, r, &task) {
		return
	}
	if err := validateTask(&task); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	id, err := db.AddTask(&task)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to add task")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"id": strconv.FormatInt(id, 10)})
}
