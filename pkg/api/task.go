package api

import (
	"net/http"

	"github.com/Unych/TODO-project/pkg/db"
)

func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "id is required")
		return
	}
	task, err := db.GetTask(id)
	if err != nil {
		taskActionError(w, err, "failed to get task")
		return
	}
	writeJSON(w, http.StatusOK, task)
}

func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	if !readJSON(w, r, &task) {
		return
	}
	if task.ID == "" {
		writeError(w, http.StatusBadRequest, "id is required")
		return
	}
	if err := validateTask(&task); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := db.UpdateTask(&task); err != nil {
		taskActionError(w, err, "failed to update task")
		return
	}
	writeJSON(w, http.StatusOK, struct{}{})
}
