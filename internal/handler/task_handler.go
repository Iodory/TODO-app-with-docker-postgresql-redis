package handler

import (
	"TODO/internal/domain"
	"TODO/internal/service"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type TaskHandler struct {
	service service.TaskService
	redis   *redis.Client
}

func NewTaskHandler(service service.TaskService, redis *redis.Client) *TaskHandler {
	return &TaskHandler{
		service: service,
		redis:   redis,
	}
}

func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var task domain.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if err := h.service.Create(&task); err != nil {
		http.Error(w, "task not created", http.StatusNotAcceptable)
		return
	}

	ctx := r.Context()
	h.redis.Del(ctx, "tasks:all")

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(task)
}

func (h *TaskHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	cached, err := h.redis.Get(ctx, "tasks:all").Result()
	if err == nil {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(cached))
		return
	}

	tasks, err := h.service.GetAll()
	if err != nil {
		http.Error(w, "failed to get tasks", http.StatusInternalServerError)
		return
	}

	jsonData, err := json.Marshal(tasks)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	h.redis.Set(ctx, "tasks:all", jsonData, 30*time.Second)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(tasks)
}

func (h *TaskHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "failed to convert id", http.StatusBadRequest)
		return
	}

	key := fmt.Sprintf("task:%d", id)

	cached, err := h.redis.Get(ctx, key).Result()
	if err == nil {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(cached))
		return
	}

	task, err := h.service.GetByID(id)
	if err != nil {
		http.Error(w, "failed to get task", http.StatusNotFound)
		return
	}

	jsonData, err := json.Marshal(task)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	h.redis.Set(ctx, key, jsonData, 30*time.Second)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(task)
}

func (h *TaskHandler) Update(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	var task domain.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		http.Error(w, "failed to parse json", http.StatusBadRequest)
		return
	}

	task.Id = id

	if err := h.service.Update(&task); err != nil {
		http.Error(w, "failed to update", http.StatusBadRequest)
		return
	}

	h.redis.Del(ctx, fmt.Sprintf("task:%d", task.Id))
	h.redis.Del(ctx, "tasks:all")

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(task)
}

func (h *TaskHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idStr := r.PathValue("id")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	if err := h.service.Delete(id); err != nil {
		http.Error(w, "failed to delete", http.StatusBadRequest)
		return
	}

	h.redis.Del(ctx, fmt.Sprintf("task:%d", id))
	h.redis.Del(ctx, "tasks:all")

	w.WriteHeader(http.StatusNoContent)
}
