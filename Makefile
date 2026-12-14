# Makefile - used by "sam build" (BuildMethod: makefile in template.yaml).
#
# SAM runs:  make build-TaskFunction   and sets ARTIFACTS_DIR to the folder whose
# content will be zipped and uploaded to Lambda. The target name must be
# "build-" + the function's logical name from template.yaml (TaskFunction).

.PHONY: build-TaskFunction test fmt clean

# Compile the Go code into a Linux executable named "bootstrap".
#   GOOS=linux GOARCH=arm64  -> build for Linux on ARM (Graviton); works from Windows/macOS too
#   CGO_ENABLED=0            -> pure Go, no C libraries needed on Lambda
#   -tags lambda.norpc       -> leaves out old go1.x code we do not need (smaller file)
#   -o .../bootstrap         -> the provided.al2023 runtime starts a file with exactly this name
build-TaskFunction:
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -o $(ARTIFACTS_DIR)/bootstrap ./cmd

# Handy shortcuts for development (not used by SAM).
test:
	go test ./...

fmt:
	gofmt -w .

clean:
	rm -rf .aws-sam
