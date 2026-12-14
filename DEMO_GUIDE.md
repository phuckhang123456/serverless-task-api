# Live Demonstration Guide

Step-by-step script for the live demo (Slide 10). Everything can be done with **cURL** or **Postman**.

> **About the example outputs:** IDs, timestamps, request IDs and the API URL in this guide are *examples*. Yours will be different. The structure of the responses is what matters.
> **Not tested on real AWS:** this guide was written without access to an AWS account. Do a full rehearsal first and compare your real output with the examples below.

---

## 0. Before the presentation (do this the day before, and again 30 minutes before)

- [ ] Deploy: `sam build` then `sam deploy` (see README sections 6-7).
- [ ] Get the endpoint and save it in a variable:

  **macOS / Linux / WSL / Git Bash**
  ```bash
  API_URL=$(aws cloudformation describe-stacks --stack-name serverless-task-api \
    --query "Stacks[0].Outputs[?OutputKey=='ApiEndpoint'].OutputValue" --output text)
  echo $API_URL
  ```
  **Windows PowerShell**
  ```powershell
  $API_URL = aws cloudformation describe-stacks --stack-name serverless-task-api `
    --query "Stacks[0].Outputs[?OutputKey=='ApiEndpoint'].OutputValue" --output text
  $API_URL
  ```
- [ ] Open these in separate windows/tabs, **already logged in to AWS and set to the same region**:
  1. Terminal (or Postman) with `API_URL` set.
  2. AWS Console -> **DynamoDB** -> Tables -> (the table named in the stack's `TableName` output) -> **Explore table items**.
  3. AWS Console -> **CloudWatch** -> Log groups -> `/aws/lambda/serverless-task-api-task-function`.
- [ ] Make one throw-away request (e.g. `curl "$API_URL/tasks"`) to check that everything works, then **delete the test tasks** if you want a clean table (DynamoDB console -> select items -> Actions -> Delete).
- [ ] Take screenshots of a successful run as a backup in case the network fails.
- [ ] Zoom the terminal font so the back row can read it.

### Windows PowerShell notes
- In PowerShell, `curl` is an alias for something else. Type **`curl.exe`** instead of `curl`.
- Quoting JSON on the command line is painful in PowerShell/cmd. Use the ready-made files in `examples/` instead:
  ```powershell
  curl.exe -i -X POST "$API_URL/tasks" -H "Content-Type: application/json" -d "@examples/create-task-1.json"
  ```
  (The same `-d @examples/create-task-1.json` form also works on macOS/Linux.)

### Postman setup (optional alternative to cURL)
1. Create a **Collection** and add a **Variable** `baseUrl` with the value of your `ApiEndpoint` (no trailing slash).
2. For POST requests: **Body -> raw -> JSON**. Postman adds the `Content-Type: application/json` header for you.
3. Use `{{baseUrl}}/tasks` as the URL.

---

## Step 1 - Create a task (POST /tasks)

**Request**

```
POST /tasks
Content-Type: application/json
```
```json
{
  "title": "Prepare AWS presentation",
  "status": "pending"
}
```

**cURL**
```bash
curl -i -X POST "$API_URL/tasks" \
  -H "Content-Type: application/json" \
  -d '{"title": "Prepare AWS presentation", "status": "pending"}'
```

**Expected response** - status `201 Created`:
```json
{
  "id": "3f2b8c1e-7a4d-4e9b-9c55-1d2e6a7b8f90",
  "title": "Prepare AWS presentation",
  "status": "pending",
  "createdAt": "2026-12-14T09:30:12Z"
}
```
**Copy the `id`** - you need it in Step 3. (e.g. `TASK_ID=3f2b8c1e-7a4d-4e9b-9c55-1d2e6a7b8f90`)

Now create a **second** task so the list in Step 2 is more interesting:
```bash
curl -X POST "$API_URL/tasks" -H "Content-Type: application/json" \
  -d '{"title": "Rehearse live demo with classmates", "status": "in-progress"}'
```

**What happens inside the system**
1. cURL sends an HTTPS request to **API Gateway**.
2. API Gateway matches the route `POST /tasks` (defined in `template.yaml`) and calls the **Lambda function**, passing the request as a JSON *event*. If no container is running, Lambda starts one first (*cold start*): `main()` runs once and creates the DynamoDB client.
3. `HandleRequest` (**Handler**) sees `RouteKey = "POST /tasks"` and calls `createTask`, which reads the JSON body.
4. `CreateTask` (**Service**) checks the title and status, generates a unique ID (UUID) and the `createdAt` time.
5. `SaveTask` (**Repository**) calls DynamoDB **PutItem**.
6. The Handler turns the task into JSON with status **201** and sends it back through API Gateway to you.

---

## Step 2 - Retrieve all tasks (GET /tasks)

**Request**: `GET /tasks` - no body.

```bash
curl "$API_URL/tasks"
```

**Expected response** - status `200 OK`, a JSON list, oldest first:
```json
[
  {
    "id": "3f2b8c1e-7a4d-4e9b-9c55-1d2e6a7b8f90",
    "title": "Prepare AWS presentation",
    "status": "pending",
    "createdAt": "2026-12-14T09:30:12Z"
  },
  {
    "id": "b7d41a02-5c36-4f18-8e2a-61c9a0f3d457",
    "title": "Rehearse live demo with classmates",
    "status": "in-progress",
    "createdAt": "2026-12-14T09:31:40Z"
  }
]
```
*(Tip: add `| python3 -m json.tool` on macOS/Linux to pretty-print.)*

**What happens inside the system**
1. API Gateway matches `GET /tasks` and invokes the same Lambda function. This time the container is probably **warm**: `main()` does not run again, so it is faster.
2. The Handler calls `getAllTasks`, then the Service's `GetAllTasks`.
3. The Repository runs a DynamoDB **Scan**, which reads every item in the table. (Fine for a small demo table; not for a big production table.)
4. The Service sorts the tasks by `createdAt`, because Scan returns them in no particular order.
5. The Handler returns the list as JSON with status **200**.

---

## Step 3 - Retrieve one task by ID (GET /tasks/{id})

**Request**: `GET /tasks/3f2b8c1e-7a4d-4e9b-9c55-1d2e6a7b8f90` - no body. *(Use the ID you copied in Step 1.)*

```bash
curl "$API_URL/tasks/$TASK_ID"
```

**Expected response** - status `200 OK`:
```json
{
  "id": "3f2b8c1e-7a4d-4e9b-9c55-1d2e6a7b8f90",
  "title": "Prepare AWS presentation",
  "status": "pending",
  "createdAt": "2026-12-14T09:30:12Z"
}
```

**What happens inside the system**
1. API Gateway matches the route pattern `GET /tasks/{id}` and puts the part of the URL after `/tasks/` into `pathParameters["id"]` of the event.
2. The Handler passes that ID to the Service's `GetTaskByID`.
3. The Repository runs a DynamoDB **GetItem** using the ID as the key. This is a direct key lookup, much cheaper and faster than Scan.
4. The task is returned with status **200**.

---

## Step 4 - Handle an invalid task ID (404)

**Request**: `GET /tasks/invalid-id-123` - no body.

```bash
curl -i "$API_URL/tasks/invalid-id-123"
```

**Expected response** - status `404 Not Found`:
```
HTTP/2 404
content-type: application/json
...

{"error":"task not found"}
```

**What happens inside the system**
1. The request reaches the Lambda function exactly like in Step 3.
2. DynamoDB `GetItem` finds nothing. It does **not** raise an error; it just returns an empty result.
3. The Repository returns "no task"; the Service converts that into its own error, `ErrTaskNotFound`.
4. The Handler's `responseForError` translates `ErrTaskNotFound` into HTTP status **404** with a JSON error message.

*This shows the layer responsibilities: the Repository reports facts, the Service decides what they mean, the Handler chooses the HTTP code.*

### Optional bonus - input validation (400)

```bash
curl -i -X POST "$API_URL/tasks" -H "Content-Type: application/json" -d '{"status": "pending"}'
```
Expected: status `400 Bad Request`, body `{"error":"invalid input: title is required"}`. The Service rejects it, so nothing is written to DynamoDB.

---

## Step 5 - Check the data in DynamoDB

### Option A: AWS Console (best for a live demo)
1. AWS Console -> **DynamoDB** -> **Tables**.
2. Click the table created by the stack (its name is in the `TableName` output; it starts with `serverless-task-api-TasksTable-`).
3. Click **Explore table items**.
4. You should see **one row per task you created**, with the attributes `id`, `title`, `status` and `createdAt`.

### Option B: AWS CLI
```bash
TABLE_NAME=$(aws cloudformation describe-stacks --stack-name serverless-task-api \
  --query "Stacks[0].Outputs[?OutputKey=='TableName'].OutputValue" --output text)

aws dynamodb scan --table-name "$TABLE_NAME"
```

**Expected output** (DynamoDB's own format; `"S"` means String):
```json
{
  "Items": [
    {
      "id":        { "S": "3f2b8c1e-7a4d-4e9b-9c55-1d2e6a7b8f90" },
      "title":     { "S": "Prepare AWS presentation" },
      "status":    { "S": "pending" },
      "createdAt": { "S": "2026-12-14T09:30:12Z" }
    }
  ],
  "Count": 2,
  "ScannedCount": 2
}
```

**What to point out:** the items are exactly what the Repository wrote with `PutItem` in Step 1. The table has a single key (`id`); the other attributes are simply stored along with it. Nothing is stored inside Lambda itself: Lambda is *stateless*, so the data must live in a service like DynamoDB.

---

## Step 6 - Check the Lambda execution logs in CloudWatch

### Option A: AWS Console
1. AWS Console -> **CloudWatch** -> **Logs** -> **Log groups**.
2. Open **`/aws/lambda/serverless-task-api-task-function`**.
3. Open the **most recent log stream** (each Lambda container writes to its own stream).
4. Logs can take a few seconds to appear: press refresh.

### Option B: Terminal (live tail while you send requests)
```bash
sam logs --stack-name serverless-task-api --tail
# or:
aws logs tail /aws/lambda/serverless-task-api-task-function --follow
```

**Expected output** (shape only; exact format, IDs and numbers differ):
```
START RequestId: 8c1d... Version: $LATEST
2026/12/14 09:30:12 Request received: POST /tasks
END RequestId: 8c1d...
REPORT RequestId: 8c1d...  Duration: 38.42 ms  Billed Duration: 39 ms  Memory Size: 128 MB  Max Memory Used: 41 MB  Init Duration: 96.10 ms

START RequestId: 5a77... Version: $LATEST
2026/12/14 09:30:55 Request received: GET /tasks
END RequestId: 5a77...
REPORT RequestId: 5a77...  Duration: 9.80 ms  Billed Duration: 10 ms  Memory Size: 128 MB  Max Memory Used: 41 MB
```

**What to point out**
- `Request received: ...` is our own `log.Printf` line in `HandleRequest`. Anything the program prints goes to CloudWatch automatically (the function's IAM role allows it).
- `START` / `END` / `REPORT` lines are written by Lambda itself.
- **`Init Duration`** appears only on a **cold start** (the first request in a new container). Warm requests do not have it.
- **`Billed Duration`** is what you pay for: you are billed for the milliseconds your code ran, not for idle time.
- If you ran the optional 404 or 400 tests, they are visible here too.

---

## Wrap-up and clean-up

- Summary sentence: *"One small Go program, no servers to manage, and AWS ran it only when requests arrived."*
- After the presentation, delete everything so nothing keeps running (the API is public and has no authentication):
  ```bash
  sam delete --stack-name serverless-task-api
  ```

## If something goes wrong during the demo

| Symptom | Quick fix |
|---------|-----------|
| First request is slow (about 1 second) | That is the cold start. Mention it: it is a Lambda concept from Slides 4-5. Send the request again and it will be faster. |
| `{"message":"Not Found"}` | The URL is probably missing `/tasks`, or `API_URL` is empty. Run `echo $API_URL`. |
| `{"message":"Internal Server Error"}` | The function failed to start. Open the CloudWatch log; check the architecture settings (README, section 6). |
| `{"error":"internal server error"}` | Our code hit an unexpected problem. The real reason is in the log line starting with `ERROR:`. |
| Console shows no items / logs | Check you are in the **same AWS region** as the deployment (top-right of the console). |
| Network is down | Show your backup screenshots and walk through the code instead. |
