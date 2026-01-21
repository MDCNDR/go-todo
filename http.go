package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func cmdServe() error {
	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, "web/index.html")
	})

	mux.HandleFunc("/tasks", tasksHandler)     // GET, POST
	mux.HandleFunc("/tasks/", taskByIDHandler) // PATCH /done, DELETE

	fmt.Println("HTTP server: http://localhost:8080")
	return http.ListenAndServe(":8080", mux)
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		tasks, err := loadTasks()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, tasks)

	case http.MethodPost:
		var req struct {
			Text string `json:"text"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid json")
			return
		}

		req.Text = strings.TrimSpace(req.Text)
		if req.Text == "" {
			writeError(w, http.StatusBadRequest, "text is required")
			return
		}

		tasks, err := loadTasks()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		nextID := 1
		for _, t := range tasks {
			if t.ID >= nextID {
				nextID = t.ID + 1
			}
		}

		task := Task{
			ID:        nextID,
			Text:      req.Text,
			Done:      false,
			CreatedAt: time.Now(),
		}
		tasks = append(tasks, task)

		if err := saveTasks(tasks); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		writeJSON(w, http.StatusCreated, task)

	default:
		w.Header().Set("Allow", "GET, POST")
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func taskByIDHandler(w http.ResponseWriter, r *http.Request) {
	// ожидаем: /tasks/{id} или /tasks/{id}/done
	path := strings.TrimPrefix(r.URL.Path, "/tasks/")
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		writeError(w, http.StatusNotFound, "not found")
		return
	}

	id, err := strconv.Atoi(parts[0])
	if err != nil {
		writeError(w, http.StatusBadRequest, "id must be number")
		return
	}

	tasks, err := loadTasks()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	switch r.Method {
	case http.MethodPatch:
		// только /done
		if len(parts) != 2 || parts[1] != "done" {
			writeError(w, http.StatusNotFound, "not found")
			return
		}

		for i := range tasks {
			if tasks[i].ID == id {
				tasks[i].Done = true
				if err := saveTasks(tasks); err != nil {
					writeError(w, http.StatusInternalServerError, err.Error())
					return
				}
				writeJSON(w, http.StatusOK, tasks[i])
				return
			}
		}
		writeError(w, http.StatusNotFound, "task not found")

	case http.MethodDelete:
		// /tasks/{id}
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
			writeError(w, http.StatusNotFound, "task not found")
			return
		}

		if err := saveTasks(newTasks); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		w.Header().Set("Allow", "PATCH, DELETE")
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
