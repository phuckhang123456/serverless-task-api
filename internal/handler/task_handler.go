// Package handler is the "front door" of the Lambda function.
//
// It speaks HTTP/API Gateway language: it reads the incoming event, decides
// which route was called, calls the Service, and builds the HTTP response.
// It contains NO business rules and NO DynamoDB code.
//
// Full request flow:
//
//	Client -> API Gateway -> Lambda (this Handler) -> Service -> Repository -> DynamoDB
//
// The answer then travels back along the same path.
package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log"

	"github.com/aws/aws-lambda-go/events"

	"serverless-task-api/internal/service"
)

// TaskHandler holds the Service it needs to do the real work.
type TaskHandler struct {
	service *service.TaskService
}

// NewTaskHandler creates the handler. It receives the Service (see main.go).
func NewTaskHandler(taskService *service.TaskService) *TaskHandler {
	return &TaskHandler{service: taskService}
}

// createTaskRequest is the JSON body we expect for POST /tasks.
type createTaskRequest struct {
	Title  string `json:"title"`
	Status string `json:"status"`
}

// HandleRequest is THE function AWS Lambda calls for every HTTP request.
//
// Receives: an API Gateway HTTP API event (payload format 2.0). It contains the
// method, path, path parameters and body of the HTTP request.
//
// Returns: the HTTP response (status code, headers, body) for API Gateway.
//
// We always return a nil error and describe problems with HTTP status codes.
// (If a Lambda function returned a Go error, API Gateway would just answer
// with a generic 500 and the client would learn nothing.)
func (h *TaskHandler) HandleRequest(ctx context.Context, request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	// These log lines appear in CloudWatch Logs.
	log.Printf("Request received: %s %s", request.RequestContext.HTTP.Method, request.RequestContext.HTTP.Path)

	// RouteKey is "<METHOD> <path pattern>", as defined in template.yaml.
	// It tells us the HTTP method and the path in one value.
	switch request.RouteKey {
	case "POST /tasks":
		return h.createTask(ctx, request.Body), nil
	case "GET /tasks":
		return h.getAllTasks(ctx), nil
	case "GET /tasks/{id}":
		return h.getTaskByID(ctx, request.PathParameters["id"]), nil
	default:
		return errorResponse(404, "route not found"), nil
	}
}

// createTask handles POST /tasks.
// Receives the raw JSON body. Returns 201 Created with the new task.
func (h *TaskHandler) createTask(ctx context.Context, body string) events.APIGatewayV2HTTPResponse {
	// Read the JSON body into a Go struct.
	var input createTaskRequest
	if err := json.Unmarshal([]byte(body), &input); err != nil {
		return errorResponse(400, "request body must be valid JSON, e.g. {\"title\": \"...\", \"status\": \"pending\"}")
	}

	// Hand over to the Service (validation + ID + timestamp + save).
	task, err := h.service.CreateTask(ctx, input.Title, input.Status)
	if err != nil {
		return responseForError(err)
	}
	return jsonResponse(201, task)
}

// getAllTasks handles GET /tasks. Returns 200 OK with a JSON list of tasks.
func (h *TaskHandler) getAllTasks(ctx context.Context) events.APIGatewayV2HTTPResponse {
	tasks, err := h.service.GetAllTasks(ctx)
	if err != nil {
		return responseForError(err)
	}
	return jsonResponse(200, tasks)
}

// getTaskByID handles GET /tasks/{id}.
// Receives the id taken from the URL. Returns 200 OK, or 404 if it does not exist.
func (h *TaskHandler) getTaskByID(ctx context.Context, id string) events.APIGatewayV2HTTPResponse {
	task, err := h.service.GetTaskByID(ctx, id)
	if err != nil {
		return responseForError(err)
	}
	return jsonResponse(200, task)
}

// responseForError translates an error from the Service into an HTTP response.
func responseForError(err error) events.APIGatewayV2HTTPResponse {
	switch {
	case errors.Is(err, service.ErrInvalidInput):
		return errorResponse(400, err.Error())
	case errors.Is(err, service.ErrTaskNotFound):
		return errorResponse(404, err.Error())
	default:
		// Unexpected problem (e.g. DynamoDB unreachable).
		// Log the details for us, but show the client a short generic message.
		log.Printf("ERROR: %v", err)
		return errorResponse(500, "internal server error")
	}
}

// jsonResponse converts any Go value to JSON and wraps it in an HTTP response.
func jsonResponse(statusCode int, data any) events.APIGatewayV2HTTPResponse {
	body, err := json.Marshal(data)
	if err != nil {
		log.Printf("ERROR: could not create JSON response: %v", err)
		return events.APIGatewayV2HTTPResponse{StatusCode: 500, Body: "internal server error"}
	}
	return events.APIGatewayV2HTTPResponse{
		StatusCode: statusCode,
		Headers:    map[string]string{"Content-Type": "application/json"},
		Body:       string(body),
	}
}

// errorResponse builds a JSON error such as {"error":"task not found"}.
func errorResponse(statusCode int, message string) events.APIGatewayV2HTTPResponse {
	return jsonResponse(statusCode, map[string]string{"error": message})
}
