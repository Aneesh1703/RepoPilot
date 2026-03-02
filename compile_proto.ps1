$ErrorActionPreference = "Stop"

$PROTO_DIR = "cli/proto"
$GO_OUT_DIR = "cli/internal/proto"
$PYTHON_OUT_DIR = "repopilot/env"

Write-Host "Cleaning up old generated proto files..."
if (Test-Path $GO_OUT_DIR) { Remove-Item -Recurse -Force $GO_OUT_DIR }
if (Test-Path "$PYTHON_OUT_DIR/*_pb2*.py") { Remove-Item -Force "$PYTHON_OUT_DIR/*_pb2*.py" }

Write-Host "Compiling Protobuf for Go..."
if (-not (Test-Path $GO_OUT_DIR)) { New-Item -ItemType Directory -Path $GO_OUT_DIR | Out-Null }
protoc --proto_path=$PROTO_DIR --go_out=$GO_OUT_DIR --go_opt=paths=source_relative --go-grpc_out=$GO_OUT_DIR --go-grpc_opt=paths=source_relative "$PROTO_DIR/environment.proto"
Write-Host "Go stubs generated in $GO_OUT_DIR" -ForegroundColor Green

Write-Host "Compiling Protobuf for Python..."
if (-not (Test-Path $PYTHON_OUT_DIR)) { New-Item -ItemType Directory -Path $PYTHON_OUT_DIR | Out-Null }
.\venv\Scripts\python.exe -m grpc_tools.protoc --proto_path=$PROTO_DIR --python_out=$PYTHON_OUT_DIR --grpc_python_out=$PYTHON_OUT_DIR "$PROTO_DIR/environment.proto"
Write-Host "Python stubs generated in $PYTHON_OUT_DIR" -ForegroundColor Green
