// Package service contains the business logic ("the rules") of the application.
//
// Layer rule:  Handler -> Service -> Repository -> DynamoDB
// The Service knows NOTHING about HTTP or API Gateway, and NOTHING about
// DynamoDB. It only decides what is valid and what a new task looks like.
package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"

	"serverless-task-api/internal/model"
)

// Errors that the Handler turns into HTTP status codes:
//
//	ErrInvalidInput -> 400 Bad Request
//	ErrTaskNotFound -> 404 Not Found
var (
	ErrInvalidInput = errors.New("invalid input")
	ErrTaskNotFound = errors.New("task not found")
)

// defaultStatus is used when the client does not send a status.
const defaultStatus = "pending"

// allowedStatuses lists the only status values we accept.
var allowedStatuses = map[string]bool{
	"pending":     true,
	"in-progress": true,
	"done":        true,
}

// TaskStore describes what the Service needs from "a place to keep tasks".
//
// This is the ONLY interface in the project. DynamoDBRepository satisfies it
// automatically. It exists so unit tests can use a tiny in-memory fake instead
// of a real DynamoDB table.
type TaskStore interface {
	SaveTask(ctx context.Context, task model.Task) error
	GetTaskByID(ctx context.Context, id string) (*model.Task, error)
	GetAllTasks(ctx context.Context) ([]model.Task, error)
}

// TaskService implements the three use cases of the application.
type TaskService struct {
	store TaskStore
}

// NewTaskService creates the service. It receives the repository (see main.go).
func NewTaskService(store TaskStore) *TaskService {
	return &TaskService{store: store}
}

// CreateTask validates the input, builds a new Task and saves it.
//
// Receives: the title and status sent by the client.
//
// Returns: the saved Task (with its generated ID and createdAt),
// or ErrInvalidInput if the title or status is not acceptable.
func (s *TaskService) CreateTask(ctx context.Context, title string, status string) (model.Task, error) {
	// Step 1: validate.
	title = strings.TrimSpace(title)
	if title == "" {
		return model.Task{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	status = strings.TrimSpace(status)
	if status == "" {
		status = defaultStatus
	}
	if !allowedStatuses[status] {
		return model.Task{}, fmt.Errorf("%w: status must be pending, in-progress or done", ErrInvalidInput)
	}

	// Step 2: build the task. The server (not the client) creates ID and time.
	task := model.Task{
		ID:        uuid.NewString(),
		Title:     title,
		Status:    status,
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}

	// Step 3: save it through the Repository.
	if err := s.store.SaveTask(ctx, task); err != nil {
		return model.Task{}, err
	}
	return task, nil
}

// GetAllTasks returns every task, oldest first.
//
// Returns: the list of tasks, or an error from the Repository.
func (s *TaskService) GetAllTasks(ctx context.Context) ([]model.Task, error) {
	tasks, err := s.store.GetAllTasks(ctx)
	if err != nil {
		return nil, err
	}

	// DynamoDB Scan returns items in no particular order,
	// so we sort them by creation time to get a predictable result.
	sort.Slice(tasks, func(i, j int) bool {
		return tasks[i].CreatedAt < tasks[j].CreatedAt
	})
	return tasks, nil
}

// GetTaskByID returns one task.
//
// Receives: the task ID from the URL.
// Returns: the Task, or ErrTaskNotFound if no task has this ID.
func (s *TaskService) GetTaskByID(ctx context.Context, id string) (model.Task, error) {
	task, err := s.store.GetTaskByID(ctx, id)
	if err != nil {
		return model.Task{}, err
	}
	if task == nil {
		return model.Task{}, ErrTaskNotFound
	}
	return *task, nil
}
