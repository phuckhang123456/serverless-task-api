# Serverless Task Management API

**Serverless Computing with AWS Lambda & Go** - source code for a university presentation and live demo.

A tiny REST API for tasks, built with **Go**, **AWS Lambda** (`provided.al2023` runtime), **Amazon API Gateway (HTTP API)** and **Amazon DynamoDB**, deployed with the **AWS SAM CLI**.

| Method | Path          | What it does                | Success | Errors                          |
|--------|---------------|-----------------------------|---------|---------------------------------|
| POST   | `/tasks`      | Create a task               | `201`   | `400` bad JSON / missing title  |
| GET    | `/tasks`      | List all tasks              | `200`   |                                 |
| GET    | `/tasks/{id}` | Get one task by its ID      | `200`   | `404` task not found            |

> Other documents in this project:
> - **[PRESENTATION_GUIDE.md](PRESENTATION_GUIDE.md)** - which code to show on which slide (Slides 6-10 in detail).
> - **[DEMO_GUIDE.md](DEMO_GUIDE.md)** - step-by-step live demo script with expected responses.

---

## 1. Architecture

```
                        +-------------------------------- AWS Lambda (ONE function) --------------------------------+
                        |                                                                                           |
 Client  --HTTPS-->  API Gateway  -->  Handler  -->  Service  -->  Repository  --AWS SDK-->  DynamoDB table "Tasks"
 (curl/Postman)      (HTTP API)        HTTP only     rules only    DynamoDB only
                                       (400/404/201) (validate,    (PutItem, GetItem,
                                                      ID, time)     Scan)
```

* **API Gateway** receives the HTTP request and turns it into an *event* for Lambda.
* **Lambda** runs our Go program (`bootstrap`) once per event. There are no servers to manage.
* **Handler** reads the event (method + path), calls the Service, and builds the HTTP response.
* **Service** holds the business rules: validate the title/status, generate the ID and timestamp.
* **Repository** is the only code that talks to **DynamoDB**.
* **CloudWatch Logs** automatically receives everything the function prints (`log.Printf`).

## 2. Project structure

```
serverless-task-api/
├── cmd/
│   └── main.go                          # Starts the Lambda: reads TABLE_NAME, wires the layers, lambda.Start
├── internal/
│   ├── model/task.go                    # The Task struct (shared by all layers)
│   ├── handler/
│   │   ├── task_handler.go              # Handler: API Gateway event -> Service -> HTTP response
│   │   └── task_handler_test.go         # Unit tests for request handling
│   ├── service/
│   │   ├── task_service.go              # Service: business logic
│   │   └── task_service_test.go         # Unit tests for business logic
│   └── repository/
│       └── dynamodb_repository.go       # Repository: DynamoDB calls (PutItem / GetItem / Scan)
├── examples/                            # Sample JSON request bodies for curl/Postman
├── template.yaml                        # AWS SAM template: Lambda, API Gateway, DynamoDB, IAM, logs
├── samconfig.toml                       # Default `sam deploy` settings (stack name, etc.)
├── Makefile                             # Tells SAM how to compile Go into "bootstrap"
├── go.mod / go.sum                      # Go module + pinned dependency versions
├── README.md                            # This file
├── DEMO_GUIDE.md                        # Live demo script
└── PRESENTATION_GUIDE.md                # Code <-> slides mapping
```

Only one thing differs from the suggested structure: a tiny `internal/model/task.go` was added. Without it, the Service and the Repository would have to import each other (an import cycle that Go does not allow).

## 3. Prerequisites

| Tool | Version | Check with |
|------|---------|------------|
| Go | **1.24 or newer** | `go version` |
| AWS CLI | v2 | `aws --version` |
| AWS SAM CLI | recent | `sam --version` |
| `make` | any | `make --version` |
| curl or Postman | any | `curl --version` |

Install links: [Go](https://go.dev/dl/) · [AWS CLI](https://docs.aws.amazon.com/cli/latest/userguide/getting-started-install.html) · [SAM CLI](https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/install-sam-cli.html)

* **Docker is NOT needed** (only for `sam local`, which we do not use).
* **Windows:** SAM's custom-runtime build calls `make`. Easiest options: use **WSL 2** (Ubuntu) and run everything there, or install `make` (e.g. `choco install make`) and use **Git Bash**.

## 4. Configure AWS credentials

You need an AWS account and an IAM identity that may create CloudFormation stacks, Lambda functions, API Gateway APIs, DynamoDB tables, IAM roles, CloudWatch log groups and an S3 bucket (for a personal demo account, `AdministratorAccess` is the simplest).

```bash
aws configure
# AWS Access Key ID:      <your access key>
# AWS Secret Access Key:  <your secret key>
# Default region name:    ap-southeast-1     (or any region you like)
# Default output format:  json
```

Check that it works:

```bash
aws sts get-caller-identity
```

Credentials are stored on your computer in `~/.aws/credentials`. They are **never** in this project, and the Go code contains no keys: inside Lambda, the function automatically uses its own IAM role.

> If your university gives you a restricted account (for example an AWS Academy Learner Lab), the credentials also include a *session token* and you may not be allowed to create IAM roles. See *Troubleshooting* below.

## 5. Run the tests (no AWS needed)

```bash
go mod tidy        # downloads dependencies and completes go.sum (needs internet)
gofmt -l .         # prints nothing when formatting is correct
go vet ./...
go test ./...
```

The unit tests use a small in-memory fake instead of DynamoDB, so they run anywhere.

## 6. Build

```bash
sam build
```

What happens:

1. SAM reads `template.yaml` and sees `BuildMethod: makefile` on `TaskFunction`.
2. It runs `make build-TaskFunction` from the `Makefile`.
3. That compiles the Go code for **Linux / ARM64** into an executable named **`bootstrap`**:
   ```
   GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -o $(ARTIFACTS_DIR)/bootstrap ./cmd
   ```
4. The result is placed in `.aws-sam/build/TaskFunction/bootstrap`.

This works from Windows, macOS or Linux because Go can cross-compile.

**Packaging:** Lambda needs a `.zip` file containing `bootstrap` at the top level. You do not zip anything by hand: `sam deploy` zips the build folder and uploads it to S3 for you. (If you ever want to do it manually:
`GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -o bootstrap ./cmd && zip function.zip bootstrap`.)

> **x86 instead of ARM?** Change `GOARCH=arm64` to `GOARCH=amd64` in the `Makefile` **and** `arm64` to `x86_64` under `Architectures` in `template.yaml`. The two must match.

## 7. Deploy

```bash
sam deploy
```

`samconfig.toml` already contains the stack name (`serverless-task-api`) and options. SAM will:

1. Upload the zipped `bootstrap` to an S3 bucket it manages.
2. Create a CloudFormation stack with: the DynamoDB table, the Lambda function + IAM role, the HTTP API and the log group.
3. Print the **Outputs** when finished (about 1-2 minutes).

Prefer to be asked questions step by step? Use `sam deploy --guided` instead.

## 8. Get the API endpoint

It is printed in the `Outputs` section at the end of `sam deploy` (key `ApiEndpoint`). You can show it again at any time:

```bash
aws cloudformation describe-stacks --stack-name serverless-task-api \
  --query "Stacks[0].Outputs[?OutputKey=='ApiEndpoint'].OutputValue" --output text
```

Example result: `https://abc123xyz.execute-api.ap-southeast-1.amazonaws.com`

Save it in a variable (macOS / Linux / WSL / Git Bash):

```bash
API_URL=$(aws cloudformation describe-stacks --stack-name serverless-task-api \
  --query "Stacks[0].Outputs[?OutputKey=='ApiEndpoint'].OutputValue" --output text)
echo $API_URL
```

## 9. Test the deployed API

```bash
# Create a task
curl -X POST "$API_URL/tasks" -H "Content-Type: application/json" \
  -d '{"title": "Prepare AWS presentation", "status": "pending"}'

# List all tasks
curl "$API_URL/tasks"

# Get one task (replace the ID with one from the previous responses)
curl "$API_URL/tasks/PUT-A-REAL-ID-HERE"

# Invalid ID -> 404
curl -i "$API_URL/tasks/invalid-id-123"
```

The full demo script, with expected responses, is in **[DEMO_GUIDE.md](DEMO_GUIDE.md)**.

## 10. View logs

```bash
sam logs --stack-name serverless-task-api --tail
# or
aws logs tail /aws/lambda/serverless-task-api-task-function --follow
```

## 11. Clean up (so nothing keeps costing money)

```bash
sam delete --stack-name serverless-task-api
```

This removes the Lambda function, API, table (and its data), IAM role and logs.

---

## Design decisions (good answers for Q&A)

| Decision | Reason |
|----------|--------|
| One Lambda function for all three routes | Simplest to explain and deploy. API Gateway sends each route to the same function; the handler looks at `RouteKey` (`"POST /tasks"`, ...). |
| `provided.al2023` + `bootstrap` | Go is not a managed Lambda runtime any more (`go1.x` is deprecated). Go is compiled to a native executable and run on the OS-only runtime. |
| `Scan` for "get all tasks" | Easy to understand and fine for a small demo table. Scan reads **every** item and returns at most 1 MB per call, so it becomes slow and costly on big tables. Production code uses `Query` with keys/indexes and pagination. |
| Strongly consistent reads | A task you just created is always visible immediately, which avoids a confusing live demo. |
| Inline IAM policy with 3 actions | Least privilege: only `PutItem`, `GetItem`, `Scan`, only on this one table. |
| `PAY_PER_REQUEST` table | No capacity planning; matches the serverless "pay only for use" idea. |
| One small interface (`TaskStore`) | Only used so unit tests can replace DynamoDB with a fake. Everything else is plain structs and functions. |
| No authentication | Out of scope for the demo. The API is **public**: delete the stack after the presentation. |

## Troubleshooting

| Problem | Likely cause / fix |
|---------|--------------------|
| `make: command not found` during `sam build` | Install `make` (Windows: use WSL 2, or `choco install make`). |
| `missing go.sum entry` | Run `go mod tidy` once (needs internet). |
| `requires go >= 1.24` | Update Go (`go version`). |
| `Unable to locate credentials` | Run `aws configure`, then `aws sts get-caller-identity`. |
| `sam deploy` says the stack is in `ROLLBACK_COMPLETE` | Run `sam delete --stack-name serverless-task-api`, then deploy again. |
| HTTP `500` | Open the CloudWatch logs. If the body is `{"error":"internal server error"}`, our code logged the real reason with `ERROR:` (e.g. missing DynamoDB permission). If the body is `{"message":"Internal Server Error"}` (capital letters, from API Gateway), the function probably failed to start: check that `GOARCH` in the Makefile matches `Architectures` in `template.yaml`. |
| `{"message":"Not Found"}` | Wrong URL (missing `/tasks`) or wrong region/stack. |
| You may not create IAM roles (restricted lab account such as AWS Academy Learner Lab) | In `template.yaml`, under `TaskFunction.Properties`, remove the `Policies:` block and add `Role: arn:aws:iam::<YOUR_ACCOUNT_ID>:role/LabRole`. Ask your lecturer which role your account provides. |

---

## What has been verified, and what has not

**Verified locally (in the sandbox where this project was prepared):**

* `go.mod` is valid; dependencies are pinned and `go mod verify` passes.
* `gofmt -l .` reports nothing; `go vet ./...` is clean.
* `go test ./...` passes (Service and Handler unit tests).
* `sam validate --lint` reports a valid template, and `sam build` runs the Makefile and produces a Linux ARM64 `bootstrap`.
* The real compiled program (using the real Repository code and AWS SDK) was run against an **emulated** DynamoDB (the open-source `moto` server) and a fake Lambda Runtime API, with API-Gateway-style events: all three routes, plus the 400 and 404 cases, behaved as documented.

**NOT verified (needs an AWS account, which was not available):**

* `sam deploy` to real AWS, real IAM permission checks, real API Gateway routing, real DynamoDB and CloudWatch behavior, and the exact console screens and log lines. The example outputs in the guides show the expected *shape*; your IDs, timestamps and URLs will differ.

Please do a **full rehearsal deployment before the presentation day**.
"# NetCentricPresentation" 
