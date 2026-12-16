package api

import (
	"net/http"

	"github.com/Unych/TODO-project/pkg/db"
)

const tasksLimit = 50

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	tasks, err := db.Tasks(tasksLimit, r.URL.Query().Get("search"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get tasks")
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Tasks []*db.Task `json:"tasks"`
	}{Tasks: tasks})
}
