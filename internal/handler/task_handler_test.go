package handler

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/aws/aws-lambda-go/events"

	"serverless-task-api/internal/model"
	"serverless-task-api/internal/service"
)

// fakeStore is an in-memory replacement for DynamoDB (no AWS needed for tests).
type fakeStore struct {
	tasks map[string]model.Task
}

func (f *fakeStore) SaveTask(ctx context.Context, task model.Task) error {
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

// newTestHandler builds a real Handler + real Service on top of the fake store.
func newTestHandler() *TaskHandler {
	store := &fakeStore{tasks: map[string]model.Task{}}
	return NewTaskHandler(service.NewTaskService(store))
}

// send simulates API Gateway calling our Lambda function.
func send(t *testing.T, h *TaskHandler, routeKey string, body string, id string) events.APIGatewayV2HTTPResponse {
	t.Helper()
	request := events.APIGatewayV2HTTPRequest{
		RouteKey: routeKey,
		Body:     body,
	}
	if id != "" {
		request.PathParameters = map[string]string{"id": id}
	}
	response, err := h.HandleRequest(context.Background(), request)
	if err != nil {
		t.Fatalf("HandleRequest returned an error: %v", err)
	}
	return response
}

func TestPostTasks_CreatesTask(t *testing.T) {
	h := newTestHandler()

	response := send(t, h, "POST /tasks", `{"title":"Prepare AWS presentation","status":"pending"}`, "")

	if response.StatusCode != 201 {
		t.Fatalf("expected 201, got %d (%s)", response.StatusCode, response.Body)
	}
	var task model.Task
	if err := json.Unmarshal([]byte(response.Body), &task); err != nil {
		t.Fatalf("response body is not valid JSON: %v", err)
	}
	if task.ID == "" || task.CreatedAt == "" || task.Title != "Prepare AWS presentation" {
		t.Errorf("unexpected response task: %+v", task)
	}
	if response.Headers["Content-Type"] != "application/json" {
		t.Errorf("expected JSON content type, got %q", response.Headers["Content-Type"])
	}
}

func TestPostTasks_InvalidJSONReturns400(t *testing.T) {
	response := send(t, newTestHandler(), "POST /tasks", `this is not json`, "")
	if response.StatusCode != 400 {
		t.Errorf("expected 400, got %d", response.StatusCode)
	}
}

func TestPostTasks_MissingTitleReturns400(t *testing.T) {
	response := send(t, newTestHandler(), "POST /tasks", `{"status":"pending"}`, "")
	if response.StatusCode != 400 {
		t.Errorf("expected 400, got %d", response.StatusCode)
	}
}

func TestGetTasks_EmptyListIsJSONArray(t *testing.T) {
	response := send(t, newTestHandler(), "GET /tasks", "", "")
	if response.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", response.StatusCode)
	}
	if response.Body != "[]" {
		t.Errorf("expected an empty JSON array, got %s", response.Body)
	}
}

func TestGetTasks_ReturnsCreatedTasks(t *testing.T) {
	h := newTestHandler()
	send(t, h, "POST /tasks", `{"title":"Task one"}`, "")
	send(t, h, "POST /tasks", `{"title":"Task two"}`, "")

	response := send(t, h, "GET /tasks", "", "")

	var tasks []model.Task
	if err := json.Unmarshal([]byte(response.Body), &tasks); err != nil {
		t.Fatalf("response body is not a JSON list of tasks: %v", err)
	}
	if response.StatusCode != 200 || len(tasks) != 2 {
		t.Errorf("expected 200 and 2 tasks, got %d and %d", response.StatusCode, len(tasks))
	}
}

func TestGetTaskByID_FoundReturns200(t *testing.T) {
	h := newTestHandler()
	created := send(t, h, "POST /tasks", `{"title":"Rehearse demo","status":"in-progress"}`, "")
	var task model.Task
	json.Unmarshal([]byte(created.Body), &task)

	response := send(t, h, "GET /tasks/{id}", "", task.ID)

	if response.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", response.StatusCode)
	}
	var found model.Task
	json.Unmarshal([]byte(response.Body), &found)
	if found.ID != task.ID || found.Status != "in-progress" {
		t.Errorf("unexpected task: %+v", found)
	}
}

func TestGetTaskByID_UnknownIDReturns404(t *testing.T) {
	response := send(t, newTestHandler(), "GET /tasks/{id}", "", "does-not-exist")
	if response.StatusCode != 404 {
		t.Errorf("expected 404, got %d", response.StatusCode)
	}
}

func TestUnknownRouteReturns404(t *testing.T) {
	response := send(t, newTestHandler(), "DELETE /tasks/{id}", "", "abc")
	if response.StatusCode != 404 {
		t.Errorf("expected 404, got %d", response.StatusCode)
	}
}
