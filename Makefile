.PHONY: proto clean-proto setup-tools check-protoc

# Paths
PROTO_DIR = cli/proto
GO_OUT_DIR = cli/internal/proto
PYTHON_OUT_DIR = repopilot/proto

PYTHON ?= python

setup-tools:
	@echo "Installing Go Protobuf plugins..."
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	@echo "Installing Python Protobuf dependencies..."
	$(PYTHON) -m pip install grpcio-tools

check-protoc:
	@protoc --version >nul 2>&1 || (echo "ERROR: protoc not installed" && exit 1)

proto: check-protoc clean-proto proto-go proto-python

proto-go:
	@echo "Compiling Protobuf for Go..."
	$(PYTHON) -c "import os; os.makedirs('$(GO_OUT_DIR)', exist_ok=True)"
	protoc -I=$(PROTO_DIR) \
		--go_out=$(GO_OUT_DIR) --go_opt=paths=source_relative \
		--go-grpc_out=$(GO_OUT_DIR) --go-grpc_opt=paths=source_relative \
		$(PROTO_DIR)/environment.proto
	@echo "Go stubs generated."

proto-python:
	@echo "Compiling Protobuf for Python..."
	$(PYTHON) -c "import os; os.makedirs('$(PYTHON_OUT_DIR)', exist_ok=True)"
	$(PYTHON) -m grpc_tools.protoc -I=$(PROTO_DIR) \
		--python_out=$(PYTHON_OUT_DIR) \
		--grpc_python_out=$(PYTHON_OUT_DIR) \
		$(PROTO_DIR)/environment.proto
	@echo "Python stubs generated."

clean-proto:
	@echo "Cleaning generated proto files..."
	$(PYTHON) -c "import shutil; shutil.rmtree('$(GO_OUT_DIR)', ignore_errors=True)"
	$(PYTHON) -c "import glob, os; [os.remove(f) for f in glob.glob('$(PYTHON_OUT_DIR)/*_pb2.py') + glob.glob('$(PYTHON_OUT_DIR)/*_pb2_grpc.py')]"