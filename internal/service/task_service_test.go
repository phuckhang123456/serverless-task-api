package service

import (
	"context"
	"errors"
	"testing"

	"serverless-task-api/internal/model"
)

// fakeStore is a tiny in-memory replacement for the DynamoDB repository.
// It lets us test the business logic without any AWS account.
type fakeStore struct {
	tasks   map[string]model.Task
	saveErr error // set this to simulate a database failure
}

func newFakeStore() *fakeStore {
	return &fakeStore{tasks: map[string]model.Task{}}
}

func (f *fakeStore) SaveTask(ctx context.Context, task model.Task) error {
	if f.saveErr != nil {
		return f.saveErr
	}
	f.tasks[task.ID] = task
	return nil
}

func (f *fakeStore) GetTaskByID(ctx context.Context, id string) (*model.Task, error) {
	task, found := f.tasks[id]
	if !found {
		return nil, nil
	}
	return &task, nil
}

func (f *fakeStore) GetAllTasks(ctx context.Context) ([]model.Task, error) {
	all := []model.Task{}
	for _, task := range f.tasks {
		all = append(all, task)
	}
	return all, nil
}

func TestCreateTask_GeneratesIDAndTimestampAndSaves(t *testing.T) {
	store := newFakeStore()
	svc := NewTaskService(store)

	task, err := svc.CreateTask(context.Background(), "Prepare AWS presentation", "pending")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if task.ID == "" {
		t.Error("expected a generated ID")
	}
	if task.CreatedAt == "" {
		t.Error("expected a createdAt timestamp")
	}
	if task.Title != "Prepare AWS presentation" || task.Status != "pending" {
		t.Errorf("unexpected task content: %+v", task)
	}
	if _, saved := store.tasks[task.ID]; !saved {
		t.Error("task was not saved in the store")
	}
}

func TestCreateTask_EmptyStatusDefaultsToPending(t *testing.T) {
	svc := NewTaskService(newFakeStore())

	task, err := svc.CreateTask(context.Background(), "Write slides", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if task.Status != "pending" {
		t.Errorf("expected status pending, got %q", task.Status)
	}
}

func TestCreateTask_RejectsEmptyTitle(t *testing.T) {
	svc := NewTaskService(newFakeStore())

	_, err := svc.CreateTask(context.Background(), "   ", "pending")
	if !errors.Is(err, ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got %v", err)
	}
}

func TestCreateTask_RejectsUnknownStatus(t *testing.T) {
	svc := NewTaskService(newFakeStore())

	_, err := svc.CreateTask(context.Background(), "Write slides", "someday")
	if !errors.Is(err, ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got %v", err)
	}
}

func TestCreateTask_ReturnsStoreError(t *testing.T) {
	store := newFakeStore()
	store.saveErr = errors.New("database is down")
	svc := NewTaskService(store)

	_, err := svc.CreateTask(context.Background(), "Write slides", "pending")
	if err == nil {
		t.Error("expected the store error to be returned")
	}
}

func TestGetTaskByID_FoundAndNotFound(t *testing.T) {
	svc := NewTaskService(newFakeStore())
	created, _ := svc.CreateTask(context.Background(), "Rehearse demo", "in-progress")

	found, err := svc.GetTaskByID(context.Background(), created.ID)
	if err != nil || found.ID != created.ID {
		t.Errorf("expected to find the task, got %+v, %v", found, err)
	}

	_, err = svc.GetTaskByID(context.Background(), "does-not-exist")
	if !errors.Is(err, ErrTaskNotFound) {
		t.Errorf("expected ErrTaskNotFound, got %v", err)
	}
}

func TestGetAllTasks_SortedOldestFirst(t *testing.T) {
	store := newFakeStore()
	store.tasks["b"] = model.Task{ID: "b", Title: "second", CreatedAt: "2026-12-14T10:00:00Z"}
	store.tasks["a"] = model.Task{ID: "a", Title: "first", CreatedAt: "2026-12-14T09:00:00Z"}
	store.tasks["c"] = model.Task{ID: "c", Title: "third", CreatedAt: "2026-12-14T11:00:00Z"}
	svc := NewTaskService(store)

	tasks, err := svc.GetAllTasks(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tasks) != 3 || tasks[0].ID != "a" || tasks[1].ID != "b" || tasks[2].ID != "c" {
		t.Errorf("tasks are not sorted by createdAt: %+v", tasks)
	}
}
