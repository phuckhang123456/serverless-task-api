// Package repository is the ONLY place in the project that talks to DynamoDB.
//
// Layer rule:  Handler -> Service -> Repository -> DynamoDB
// If we ever changed the database, only this file would need to change.
package repository

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"serverless-task-api/internal/model"
)

// DynamoDBRepository saves and loads tasks in one DynamoDB table.
type DynamoDBRepository struct {
	client    *dynamodb.Client // AWS SDK v2 client used to call DynamoDB
	tableName string           // comes from the TABLE_NAME environment variable
}

// NewDynamoDBRepository creates a repository.
// It receives the DynamoDB client and the table name (both prepared in main.go).
func NewDynamoDBRepository(client *dynamodb.Client, tableName string) *DynamoDBRepository {
	return &DynamoDBRepository{client: client, tableName: tableName}
}

// SaveTask writes one task to DynamoDB (DynamoDB operation: PutItem).
//
// Receives: a complete Task (the Service already generated ID and createdAt).
// Returns: nil on success, or an error if DynamoDB rejected the request.
func (r *DynamoDBRepository) SaveTask(ctx context.Context, task model.Task) error {
	// Convert the Go struct into DynamoDB's attribute format.
	item, err := attributevalue.MarshalMap(task)
	if err != nil {
		return fmt.Errorf("could not convert task to a DynamoDB item: %w", err)
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.tableName),
		Item:      item,
	})
	if err != nil {
		return fmt.Errorf("DynamoDB PutItem failed: %w", err)
	}
	return nil
}

// GetTaskByID reads one task using its key (DynamoDB operation: GetItem).
//
// Receives: the task ID.
//
// Returns: the task, or (nil, nil) when no task has this ID,
// or an error if the DynamoDB call itself failed.
func (r *DynamoDBRepository) GetTaskByID(ctx context.Context, id string) (*model.Task, error) {
	output, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.tableName),
		// The key is the "id" attribute, stored as a String ("S").
		Key: map[string]types.AttributeValue{
			"id": &types.AttributeValueMemberS{Value: id},
		},
		// Strongly consistent read: a task that was just created is always found.
		ConsistentRead: aws.Bool(true),
	})
	if err != nil {
		return nil, fmt.Errorf("DynamoDB GetItem failed: %w", err)
	}

	// DynamoDB does not return an error for a missing item; Item is just empty.
	if len(output.Item) == 0 {
		return nil, nil
	}

	var task model.Task
	if err := attributevalue.UnmarshalMap(output.Item, &task); err != nil {
		return nil, fmt.Errorf("could not convert DynamoDB item to a task: %w", err)
	}
	return &task, nil
}

// GetAllTasks reads every task in the table (DynamoDB operation: Scan).
//
// Receives: nothing except the context.
// Returns: all tasks (an empty list if the table is empty), or an error.
//
// WHY SCAN IS OK HERE, BUT NOT IN PRODUCTION:
// Scan reads EVERY item in the table, and one Scan call returns at most 1 MB.
// For a small demo table this is fast, cheap and very easy to understand.
// For a large table it becomes slow and expensive, because you pay to read
// every item. Real applications use Query (with a key or index) and pagination.
func (r *DynamoDBRepository) GetAllTasks(ctx context.Context) ([]model.Task, error) {
	output, err := r.client.Scan(ctx, &dynamodb.ScanInput{
		TableName:      aws.String(r.tableName),
		ConsistentRead: aws.Bool(true),
	})
	if err != nil {
		return nil, fmt.Errorf("DynamoDB Scan failed: %w", err)
	}

	tasks := []model.Task{}
	if err := attributevalue.UnmarshalListOfMaps(output.Items, &tasks); err != nil {
		return nil, fmt.Errorf("could not convert DynamoDB items to tasks: %w", err)
	}
	return tasks, nil
}
