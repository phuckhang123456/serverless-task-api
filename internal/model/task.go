// Package model holds the one data structure shared by every layer: Task.
//
// It lives in its own tiny package so that the Handler, Service and Repository
// can all use it without importing each other in a circle.
package model

// Task is a single to-do item.
//
// The same struct is used in three places:
//   - `json` tags control how it looks in the HTTP request/response body.
//   - `dynamodbav` tags control the attribute names stored in DynamoDB.
type Task struct {
	ID        string `json:"id"        dynamodbav:"id"` // unique ID, the DynamoDB partition key
	Title     string `json:"title"     dynamodbav:"title"`
	Status    string `json:"status"    dynamodbav:"status"`    // pending | in-progress | done
	CreatedAt string `json:"createdAt" dynamodbav:"createdAt"` // UTC time, e.g. 2026-12-14T09:30:00Z
}
