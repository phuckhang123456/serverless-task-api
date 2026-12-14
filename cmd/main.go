// Command main is the entry point of the Lambda function.
//
// IMPORTANT LAMBDA CONCEPT - cold start vs. warm start:
//   - Everything in main() runs ONCE, when Lambda starts a new execution
//     environment (a "cold start"): read settings, create the DynamoDB client.
//   - HandleRequest then runs once PER REQUEST. While the environment stays
//     "warm", later requests skip main() and reuse the same DynamoDB client.
//
// The compiled program is named "bootstrap" (see Makefile). That is the file
// name the provided.al2023 Lambda runtime looks for and starts.
package main

import (
	"context"
	"log"
	"os"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"

	"serverless-task-api/internal/handler"
	"serverless-task-api/internal/repository"
	"serverless-task-api/internal/service"
)

func main() {
	// 1. Read the table name from the environment variable set in template.yaml.
	tableName := os.Getenv("TABLE_NAME")
	if tableName == "" {
		log.Fatal("environment variable TABLE_NAME is not set")
	}

	// 2. Load AWS settings. Inside Lambda, the credentials and region come
	//    automatically from the function's IAM role: nothing is hardcoded.
	awsConfig, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		log.Fatalf("could not load AWS configuration: %v", err)
	}
	dynamoClient := dynamodb.NewFromConfig(awsConfig)

	// 3. Connect the layers, from the bottom up:
	//    Repository (DynamoDB) -> Service (rules) -> Handler (HTTP)
	taskRepository := repository.NewDynamoDBRepository(dynamoClient, tableName)
	taskService := service.NewTaskService(taskRepository)
	taskHandler := handler.NewTaskHandler(taskService)

	// 4. Hand our handler function to the Lambda library. From now on it waits
	//    for events from API Gateway and calls HandleRequest for each one.
	lambda.Start(taskHandler.HandleRequest)
}
