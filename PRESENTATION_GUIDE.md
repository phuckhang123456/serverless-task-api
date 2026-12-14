# Presentation Guide: Connecting the Code to the Slides

**Presentation:** *Serverless Computing with AWS Lambda & Go*
**Project:** Serverless Task Management API (this repository)

This guide tells you, slide by slide, **which file to open, which function to show, what to say, and which concept it proves**. Slides 6-10 are covered in the most detail.

---

## 1. Quick map: slides -> files

| # | Slide | Show / use these files | Main idea to prove with the code |
|---|-------|------------------------|-----------------------------------|
| 1 | Introduction | `README.md` (API table + architecture picture) | What we built and why |
| 2 | Traditional vs Serverless | `template.yaml` (what is *missing*: no servers) | No servers, no OS, no capacity planning |
| 3 | Introduction to AWS Lambda | `template.yaml` -> `TaskFunction` block | A Lambda function = code + runtime + memory + timeout + trigger |
| 4 | How AWS Lambda Works | `cmd/main.go`, `HandleRequest`, CloudWatch `REPORT` line | Event in -> handler -> response out; cold vs warm start |
| 5 | Advantages & Limitations | `template.yaml`, `dynamodb_repository.go` (`GetAllTasks`) | Auto-scaling and pay-per-use vs. cold start, stateless, 1 MB Scan limit |
| **6** | **Why Go with Lambda?** | `Makefile`, `cmd/main.go` | One small native executable, cross-compiled, simple code |
| **7** | **Application Architecture** | `template.yaml` + all 3 layers (overview only) | API Gateway -> Lambda -> DynamoDB; Handler / Service / Repository |
| **8** | **Implementing Lambda Functions with Go** | `main.go`, `task_handler.go`, `task_service.go`, `dynamodb_repository.go` | The actual Go code, in request order |
| **9** | **Deployment Process** | `Makefile`, `template.yaml`, `samconfig.toml`, terminal commands | Build -> package -> deploy with SAM; least-privilege IAM |
| **10** | **Live Demonstration** | `DEMO_GUIDE.md` | Everything working on real AWS |
| 11 | Conclusion & Q&A | Section 10 of this guide (Q&A cheat sheet) | Recap |

---

## 2. The one picture you need to remember

```
 1. Client sends HTTPS request  ->  2. API Gateway  ->  3. Lambda runs "bootstrap" (our Go program)
                                                              |
                          HANDLER  (task_handler.go)   reads the event, picks the route, builds the HTTP response
                              |
                          SERVICE  (task_service.go)   validates, creates ID + timestamp
                              |
                          REPOSITORY (dynamodb_repository.go)   PutItem / GetItem / Scan
                              |
                          4. DynamoDB table  ->  answer travels back up the same path
                          Logs from every step  ->  CloudWatch Logs
```

**Who talks to whom (one sentence each)**

| Component | Talks to | Knows about | Does NOT know about |
|-----------|----------|-------------|---------------------|
| **API Gateway** | Client, Lambda | URLs, HTTP methods | Go code, database |
| **Lambda** | API Gateway (events in/out) | Runs our program on demand | Business rules |
| **Handler** | Service | API Gateway events, HTTP status codes, JSON | DynamoDB |
| **Service** | Repository | Rules: valid title/status, ID, timestamp, "not found" | HTTP, DynamoDB |
| **Repository** | DynamoDB (via AWS SDK v2) | Table name, PutItem/GetItem/Scan | HTTP, business rules |
| **DynamoDB** | Repository | Stored items | Everything else |

---

## 3. Slides 1-5: how the project supports the theory slides

Keep these short. The goal is to give the audience one concrete example behind each concept.

### Slide 1 - Introduction
Show the API table at the top of `README.md`: three routes, one small application. Say what you will build and then demo.

### Slide 2 - Traditional vs Serverless
Open `template.yaml` and point out what is **not** there: no virtual machine, no operating system to patch, no web server to install, no load balancer, no capacity to size. The DynamoDB table uses `BillingMode: PAY_PER_REQUEST`: no capacity planning either.
*Traditional approach for the same app:* rent a server, install Linux and a web server, run a database, monitor, patch and pay 24/7 even when nobody uses the app.

### Slide 3 - Introduction to AWS Lambda
In `template.yaml`, show the `TaskFunction` block. Each line maps to a Lambda idea:

| Line | Meaning |
|------|---------|
| `Runtime: provided.al2023` | What environment runs the code |
| `Handler: bootstrap` | The file Lambda starts |
| `MemorySize: 128`, `Timeout: 10` | Resources and maximum run time |
| `Events: ... Type: HttpApi` | The **trigger**: what causes the function to run |
| `Policies:` | What the function is *allowed* to do (IAM role) |

### Slide 4 - How AWS Lambda Works
Show `cmd/main.go` and explain the **life cycle**:

1. **Cold start** - no container is ready, so Lambda creates one and runs `main()` **once** (reads `TABLE_NAME`, creates the DynamoDB client).
2. **Invoke** - `lambda.Start(...)` waits for events and calls `HandleRequest` **for every request**.
3. **Warm** - the container stays alive for a while and reuses what `main()` created, so later requests skip step 1 and are faster.
4. If traffic grows, Lambda starts **more containers in parallel** automatically.

Show it for real: in the CloudWatch log (Demo Step 6) the `REPORT` line shows `Init Duration` only for cold starts.

### Slide 5 - Advantages and Limitations
| Concept on the slide | Where you can see it in this project |
|----------------------|--------------------------------------|
| Auto-scaling | No scaling settings anywhere in `template.yaml`. AWS handles it. |
| Pay only for use | `Billed Duration` in the CloudWatch `REPORT` line; `PAY_PER_REQUEST` table |
| No server management | Nothing to patch or maintain in the project |
| Cold start (limitation) | `Init Duration` in the first log `REPORT` line |
| Stateless (limitation) | Tasks are stored in DynamoDB, never in the Go program's memory |
| Time limit (limitation) | `Timeout: 10` in `template.yaml` (Lambda's maximum is 15 minutes) |
| Service limits (limitation) | The `Scan` comment in `GetAllTasks`: max 1 MB per call, reads the whole table |
| Vendor dependency (limitation) | `events.APIGatewayV2HTTPRequest` is an AWS-specific type |

---

## 4. Slide 6 - Why Use Go with AWS Lambda?

**Files:** `Makefile`, `cmd/main.go`, `internal/handler/task_handler.go` (type `events.APIGatewayV2HTTPRequest`)

### What to show

**A. One build line creates the whole deployable program** (`Makefile`)
```make
build-TaskFunction:
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -o $(ARTIFACTS_DIR)/bootstrap ./cmd
```
Explain each piece in plain English:

| Part | Plain-English meaning |
|------|-----------------------|
| `go build` | Compile the Go source code |
| `GOOS=linux GOARCH=arm64` | Build for Linux on ARM, **even if your laptop is Windows or macOS** (Go cross-compiles) |
| `CGO_ENABLED=0` | Pure Go: no extra C libraries needed on the server |
| `-o .../bootstrap` | Name the result `bootstrap`: the file name the `provided.al2023` runtime looks for |

**B. The result is a single native file.** No interpreter, no virtual machine, no dependency folders to ship. (In our local build the file is about 14 MB.)

**C. The code is short and typed** (`main.go`): the whole start-up is about 10 meaningful lines, and the event is a typed Go struct, so mistakes are caught when you compile, not in production.

### What to say (talking points)
- **Fast start-up:** a compiled native program has no language runtime to boot, which is why Go is widely regarded as a good fit for Lambda cold starts. *(If asked for numbers, say they depend on memory size and code, and measure your own: the `Init Duration` in the CloudWatch log is your real number.)*
- **Small and efficient:** the demo runs with the minimum 128 MB of memory.
- **Simple deployment:** one file called `bootstrap` + the `provided.al2023` runtime. The old `go1.x` managed runtime is **deprecated**, so this is the current AWS-recommended way.
- **Cross-compilation:** build on any laptop for Linux servers.
- **Official libraries:** `aws-lambda-go` (Lambda integration) and AWS SDK for Go v2 (DynamoDB).

### How the project demonstrates it
The audience will see the real build (`sam build`) and the real deployment in Slides 9-10.

---

## 5. Slide 7 - Application Architecture

**Files:** `template.yaml` (overview), then one sentence per layer.

### What to show
1. The diagram from section 2 of this guide (redraw it on the slide).
2. The four resources in `template.yaml` (scroll quickly, do not read every line):

| Resource in `template.yaml` | AWS service | Role in the architecture |
|-----------------------------|-------------|--------------------------|
| `TaskHttpApi` | API Gateway (HTTP API) | Public HTTPS entry point |
| `TaskFunction` | Lambda | Runs our Go code |
| `TasksTable` | DynamoDB | Stores the tasks |
| `TaskFunctionLogGroup` | CloudWatch Logs | Keeps the function's logs |

3. The three routes (`Events:` in `TaskFunction`) all point to **one** function.

### The request journey (say this while pointing at the diagram)
1. The client sends `POST /tasks` with a JSON body.
2. **API Gateway** finds the matching route and invokes the **Lambda** function with an event.
3. The **Handler** reads the event, calls the **Service**.
4. The **Service** validates the data and creates the ID and timestamp, then calls the **Repository**.
5. The **Repository** calls **DynamoDB** (`PutItem`).
6. The answer goes back: Repository -> Service -> Handler (builds the HTTP response) -> API Gateway -> client.

### Why this design (design choices to mention)
- **One function for three routes** keeps the demo simple. In a bigger system you might split it into several functions.
- **Three layers** make each file small and explainable: HTTP in the Handler, rules in the Service, database in the Repository.
- **Least-privilege IAM:** the function may only `PutItem`, `GetItem` and `Scan` on *this one table*.

---

## 6. Slide 8 - Implementing AWS Lambda Functions with Go

This is your main code slide. **Follow the request's journey**: start at the entrance (`main.go`) and finish at the database. Put only the small snippets below on slides, and keep the full files open in your editor.

### 8.1 `cmd/main.go` - start-up (Main)

```go
tableName := os.Getenv("TABLE_NAME")                               // 1. setting from template.yaml

awsConfig, err := config.LoadDefaultConfig(context.Background())   // 2. AWS settings (credentials come from the IAM role)
dynamoClient := dynamodb.NewFromConfig(awsConfig)

taskRepository := repository.NewDynamoDBRepository(dynamoClient, tableName)   // 3. connect the layers
taskService := service.NewTaskService(taskRepository)
taskHandler := handler.NewTaskHandler(taskService)

lambda.Start(taskHandler.HandleRequest)                            // 4. wait for events
```
**Say:** "`main()` runs once per cold start. It reads the table name from an environment variable, creates the DynamoDB client, connects the three layers, and then hands our function to `lambda.Start`. From then on, Lambda calls `HandleRequest` for every request. No credentials appear in the code: the function's IAM role supplies them."

### 8.2 `internal/handler/task_handler.go` - `HandleRequest` (Handler)

```go
func (h *TaskHandler) HandleRequest(ctx context.Context, request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	log.Printf("Request received: %s %s", request.RequestContext.HTTP.Method, request.RequestContext.HTTP.Path)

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
```
**Say:** "This is the function Lambda calls. It **receives** the API Gateway event, **looks at the route** (method + path, e.g. `POST /tasks`), calls the matching function, and **returns** an HTTP response. The `log.Printf` line is what we will see in CloudWatch."

Then briefly show `createTask` (reads JSON -> calls Service -> returns 201) and `responseForError` (turns `ErrInvalidInput` into 400 and `ErrTaskNotFound` into 404).

### 8.3 `internal/service/task_service.go` - `CreateTask` (Service)

```go
task := model.Task{
	ID:        uuid.NewString(),                                // unique ID created by the server
	Title:     title,
	Status:    status,
	CreatedAt: time.Now().UTC().Format(time.RFC3339),           // timestamp created by the server
}
if err := s.store.SaveTask(ctx, task); err != nil {
	return model.Task{}, err
}
```
**Say:** "The Service holds the rules. Before this code it checks that the title is not empty and the status is valid (default `pending`). It creates the unique ID and the time, so clients cannot fake them, and asks the Repository to save the task. Notice that this file has **no HTTP and no DynamoDB code**."

### 8.4 `internal/repository/dynamodb_repository.go` - `SaveTask`, `GetTaskByID`, `GetAllTasks` (Repository)

```go
item, err := attributevalue.MarshalMap(task)          // Go struct -> DynamoDB item
_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
	TableName: aws.String(r.tableName),
	Item:      item,
})
```
**Say:** "This is the only file that talks to DynamoDB. `SaveTask` converts the Go struct into a DynamoDB item and calls `PutItem`. `GetTaskByID` uses `GetItem` with the ID as the key. `GetAllTasks` uses `Scan`."

**Scan - say this clearly:** "`Scan` reads **every item** in the table and returns at most 1 MB per call. That is fine for a small demo table, but on a large production table it is slow and expensive. Production systems use `Query` with keys or indexes, and pagination."

### 8.5 `internal/model/task.go` and the tests (optional, 20 seconds)
- `Task` has two kinds of tags: `json:"..."` (HTTP body) and `dynamodbav:"..."` (DynamoDB attribute names).
- `*_test.go` files: "The business logic and request handling are tested without AWS, using an in-memory fake. Run `go test ./...`."

### Slide 8 - concept check
| Concept | Where it appears |
|---------|------------------|
| Lambda handler function | `HandleRequest` |
| Event-driven execution | `events.APIGatewayV2HTTPRequest` is the event |
| Initialization outside the handler (cold start) | `main()` |
| Stateless function | Nothing is kept in memory between requests; data goes to DynamoDB |
| SDK usage | `dynamodb.NewFromConfig`, `PutItem`, `GetItem`, `Scan` |
| Logging to CloudWatch | `log.Printf` |

---

## 7. Slide 9 - Deployment Process

**Files:** `Makefile`, `template.yaml`, `samconfig.toml`, and a terminal.

### The pipeline (draw this on the slide)

```
Go source  --sam build-->  bootstrap (Linux executable)  --sam deploy-->  zip uploaded to S3
                                                                              |
                                                          CloudFormation creates / updates:
                                                          DynamoDB table, IAM role, Lambda function,
                                                          HTTP API, log group   ->   prints the API URL
```

### Commands to show
```bash
aws configure                 # one-time: credentials stay on your computer, not in the code
go test ./...                 # run unit tests first
sam build                     # compile Go -> "bootstrap" (runs: make build-TaskFunction)
sam deploy                    # package, upload, create resources, print Outputs
```

### What to explain
1. **Build** - `Makefile` target `build-TaskFunction` produces the `bootstrap` executable. `template.yaml` links to it with `Metadata: BuildMethod: makefile`.
2. **Package** - SAM zips the build folder (the `bootstrap` file at the top level). You do not need to zip anything by hand.
3. **Deploy** - SAM uploads the zip to S3, then asks **CloudFormation** to create everything described in `template.yaml`. This is *Infrastructure as Code*: the whole environment is reproducible from one file.
4. **Outputs** - at the end SAM prints `ApiEndpoint`, the URL you call in the demo.

### Parts of `template.yaml` worth highlighting

**Environment variable (no hardcoded names):**
```yaml
Environment:
  Variables:
    TABLE_NAME: !Ref TasksTable
```

**Least-privilege permissions:**
```yaml
Policies:
  - Version: '2012-10-17'
    Statement:
      - Effect: Allow
        Action: [dynamodb:PutItem, dynamodb:GetItem, dynamodb:Scan]
        Resource: !GetAtt TasksTable.Arn
```
"The function can only do these three things on this one table. It cannot delete data or touch any other table."

**Triggers (the three routes):**
```yaml
Events:
  CreateTask:   { Type: HttpApi, Properties: { ApiId: !Ref TaskHttpApi, Path: /tasks,      Method: POST } }
  GetAllTasks:  { Type: HttpApi, Properties: { ApiId: !Ref TaskHttpApi, Path: /tasks,      Method: GET  } }
  GetTaskById:  { Type: HttpApi, Properties: { ApiId: !Ref TaskHttpApi, Path: /tasks/{id}, Method: GET  } }
```
(The real file writes these out in longer form; the meaning is the same.)

**CloudWatch logging:** SAM automatically gives the function permission to write logs (the standard `AWSLambdaBasicExecutionRole`), and `TaskFunctionLogGroup` keeps them for 7 days.

### Security message
- Credentials live in `~/.aws/credentials`, never in the repository.
- Inside AWS the function uses an IAM **role**, not keys.
- The demo API has **no authentication**; mention that real APIs add an authorizer, and that you delete the stack after the demo.

---

## 8. Slide 10 - Live Demonstration

**File:** `DEMO_GUIDE.md` (full script with expected output).

| Demo step | Request | Code that runs | Concept shown |
|-----------|---------|----------------|---------------|
| 1. Create task | `POST /tasks` | `createTask` -> `CreateTask` -> `SaveTask` (PutItem) | Event-driven function; Service creates ID |
| 2. List tasks | `GET /tasks` | `getAllTasks` -> `GetAllTasks` (Scan + sort) | Scan; stateless function reading shared state |
| 3. One task | `GET /tasks/{id}` | `getTaskByID` -> `GetTaskByID` (GetItem) | Path parameters; key lookup |
| 4. Bad ID | `GET /tasks/invalid-id-123` | `ErrTaskNotFound` -> `responseForError` -> 404 | Layer responsibilities; error handling |
| 5. DynamoDB | Console / `aws dynamodb scan` | (none: inspecting the result) | Data persists outside Lambda |
| 6. CloudWatch | Console / `sam logs --tail` | `log.Printf` + Lambda's START/END/REPORT | Observability, billed duration, cold start (`Init Duration`) |

Tips: pre-warm the function with one request, keep the DynamoDB and CloudWatch tabs already open in the correct region, and have backup screenshots.

---

## 9. Suggested order for explaining the code

### Standard order (about 8-10 minutes of code across Slides 6-9)

| Order | Slide | Open this | Time | One-sentence message |
|-------|-------|-----------|------|----------------------|
| 1 | 6 | `Makefile` (the `go build` line) | 1 min | "Go compiles to one Linux file called `bootstrap`." |
| 2 | 7 | `template.yaml` (scroll through the four resources) | 1.5 min | "These four AWS services make up the architecture." |
| 3 | 8 | `cmd/main.go` | 1.5 min | "`main` runs once, wires the layers, and starts Lambda." |
| 4 | 8 | `task_handler.go` -> `HandleRequest` | 1.5 min | "The Handler turns an API Gateway event into a function call and back into HTTP." |
| 5 | 8 | `task_service.go` -> `CreateTask` | 1 min | "The Service holds the rules and creates ID and time." |
| 6 | 8 | `dynamodb_repository.go` -> `SaveTask`, `GetAllTasks` | 1.5 min | "The Repository is the only code that talks to DynamoDB. Scan is OK for demos only." |
| 7 | 9 | Terminal: `sam build`, `sam deploy` | 1-2 min | "Two commands: build the executable, deploy the whole stack." |
| 8 | 9 | `template.yaml` (`Policies`, `Events`, `Environment`) | 1 min | "Least-privilege permissions and the three routes." |
| 9 | 10 | `DEMO_GUIDE.md` | 5-7 min | "Now we see it running on AWS." |

### If you are short of time (2-3 minutes of code)
Show only `main.go` -> `HandleRequest` -> `SaveTask`, and the `Policies` block in `template.yaml`. Then go straight to the demo.

### Tips for a smooth code walk-through
- Increase editor font size; collapse everything except the function you are discussing.
- Always say the three words for each function: **receives** (input), **does** (action), **returns** (output). Every important function has a comment written in exactly this style.
- Whenever you move to a new layer, re-point to the architecture diagram: "we are here now."

---

## 10. Slide 11 - Conclusion & Q&A

### Conclusion (three sentences)
1. We wrote a small Go program, compiled it to one `bootstrap` file, and described all the infrastructure in one `template.yaml`.
2. AWS ran it only when requests arrived, scaled it automatically, and we paid only for execution time.
3. Serverless is a strong fit for event-driven, spiky or small workloads, but it requires thinking about cold starts, statelessness and service limits.

### Q&A cheat sheet

| Likely question | Short answer |
|-----------------|--------------|
| **Why Lambda instead of a normal server (EC2)?** | No servers to manage, automatic scaling, pay per request. A server may be better for constant heavy load, very long tasks, or special software needs. |
| **What is a cold start?** | The extra time to create a new execution environment and run `main()` before the first request. You can see it as `Init Duration` in the log. Warm requests skip it. |
| **Why is it called "serverless" if servers exist?** | Servers still exist, but AWS manages them. You do not provision, patch or scale them. |
| **How does it scale?** | Lambda starts more copies of the function in parallel when more requests arrive. Each copy handles one request at a time. |
| **Why `provided.al2023` and `bootstrap`?** | Go is compiled to a native executable. The `go1.x` managed runtime is deprecated, so Go uses the OS-only runtime, which starts a file named `bootstrap`. |
| **Why arm64?** | AWS Graviton (ARM) processors are generally cheaper per millisecond than x86. It is one setting; you can switch to x86_64 (README section 6). |
| **Why one function for three routes?** | Simplicity for the demo. Several functions would allow separate permissions and scaling per route, at the cost of more things to deploy. |
| **Why `Scan`?** | It is the simplest way to list everything. It reads the whole table, so on big tables use `Query` with indexes and pagination. |
| **Where are the AWS credentials?** | Not in the code. On your computer: `~/.aws/credentials`. In AWS: the function's IAM role. |
| **Is this API secure?** | The demo has no authentication on purpose. In production you would add an authorizer (JWT / Cognito / IAM), validation limits, throttling and HTTPS-only (already provided by API Gateway). |
| **How much does it cost?** | Lambda charges per request and per millisecond of execution, DynamoDB on-demand charges per read/write. A demo costs almost nothing, but check the current AWS pricing pages and your free tier. |
| **Can Lambda store data between requests?** | Not reliably. Containers can be created or destroyed at any time, so data must be stored in a service like DynamoDB or S3. |
| **What is the maximum run time?** | 15 minutes per invocation. Our function is configured with 10 seconds. |
| **What is SAM?** | AWS Serverless Application Model: a short way to describe serverless resources in YAML, plus the CLI (`sam build`, `sam deploy`) that builds and deploys them via CloudFormation. |
| **How did you test it?** | Unit tests (`go test ./...`) with an in-memory fake, plus the live test on AWS in the demo. |
| **What would you improve next?** | Authentication, update/delete endpoints, pagination, `Query` with an index, structured logging, and monitoring alarms. |

---

## 11. Glossary (beginner-friendly)

| Term | Meaning |
|------|---------|
| **Serverless** | You write code; the cloud provider runs and scales the servers for you. |
| **AWS Lambda** | AWS service that runs your function when an event happens. |
| **Event** | A message that triggers a function (here: an HTTP request, converted by API Gateway). |
| **Handler** | The function Lambda calls for every event. (Also the name of our first layer.) |
| **Cold start / warm start** | New container vs. reused container. |
| **API Gateway (HTTP API)** | The public HTTPS front door that forwards requests to Lambda. |
| **DynamoDB** | AWS's serverless NoSQL database; stores items identified by a key. |
| **Scan / Query / GetItem / PutItem** | DynamoDB operations: read everything / read by key condition / read one item by key / write one item. |
| **IAM role** | The set of permissions the function has. |
| **Least privilege** | Give only the permissions that are really needed. |
| **SAM / CloudFormation** | Tools that create AWS resources from a template file (Infrastructure as Code). |
| **CloudWatch Logs** | AWS service that stores log output. |
| **`bootstrap`** | The executable file that the custom Lambda runtime starts. |
