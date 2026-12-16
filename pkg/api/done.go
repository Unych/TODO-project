package api

import (
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/Unych/TODO-project/pkg/db"
)

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "id is required")
		return
	}
	if err := db.DeleteTask(id); err != nil {
		taskActionError(w, err, "database operation failed")
		return
	}
	writeJSON(w, http.StatusOK, struct{}{})
}

func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	id := r.URL.Query().Get("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "id is required")
		return
	}
	task, err := db.GetTask(id)
	if err != nil {
		taskActionError(w, err, "database operation failed")
		return
	}
	if task.Repeat == "" {
		err = db.DeleteTask(id)
	} else {
		var next string
		next, err = NextDate(time.Now(), task.Date, task.Repeat)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		err = db.UpdateDate(next, id)
	}
	if err != nil {
		taskActionError(w, err, "database operation failed")
		return
	}
	writeJSON(w, http.StatusOK, struct{}{})
}

func taskActionError(w http.ResponseWriter, err error, message string) {
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "task not found")
		return
	}
	writeError(w, http.StatusInternalServerError, message)
}
