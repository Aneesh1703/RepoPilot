package server

import (
	"context"
	"fmt"
	"os/exec"
	"time"

	pb "repopilot/cli/internal/proto"
	"repopilot/cli/internal/sandbox"
)

// Handler implements the gRPC EnvironmentServer interface.
type Handler struct {
	pb.UnimplementedEnvironmentServer
	mgr *sandbox.Manager
}

func NewHandler(mgr *sandbox.Manager) *Handler {
	return &Handler{mgr: mgr}
}

func (h *Handler) Ping(ctx context.Context, req *pb.Empty) (*pb.Status, error) {
	return &pb.Status{
		Success: true,
		Message: "repopilot daemon is alive",
	}, nil
}

func (h *Handler) ProvisionWorktree(ctx context.Context, req *pb.RepoRequest) (*pb.WorktreeResponse, error) {
	wt, err := h.mgr.CreateWorktree(req.AbsoluteRepoPath, req.CommitHash, req.EnvId)
	if err != nil {
		return &pb.WorktreeResponse{
			Success:      false,
			ErrorMessage: err.Error(),
		}, nil
	}

	return &pb.WorktreeResponse{
		Success:      true,
		WorktreeId:   wt.ID,
		AbsolutePath: wt.AbsPath,
	}, nil
}

func (h *Handler) ExecuteAction(ctx context.Context, req *pb.ActionRequest) (*pb.ActionResult, error) {
	// Look up the worktree path from registry
	info, err := h.mgr.Registry().Get(req.WorktreeId)
	if err != nil {
		return &pb.ActionResult{
			Success:      false,
			ExitCode:     -1,
			ErrorMessage: err.Error(),
		}, nil
	}

	// Validate the command stays inside sandbox
	if err := h.mgr.ValidatePath(info.AbsPath); err != nil {
		return &pb.ActionResult{
			Success:      false,
			ExitCode:     -1,
			ErrorMessage: err.Error(),
		}, nil
	}

	// Execute command with timeout
	timeout := time.Duration(req.TimeoutSeconds) * time.Second
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	execCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(execCtx, "sh", "-c", req.Command)
	cmd.Dir = info.AbsPath

	stdout, err := cmd.Output()
	stderr := ""
	exitCode := int32(0)

	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = int32(exitErr.ExitCode())
			stderr = string(exitErr.Stderr)
		} else {
			return &pb.ActionResult{
				Success:      false,
				ExitCode:     -1,
				ErrorMessage: fmt.Sprintf("exec error: %v", err),
			}, nil
		}
	}

	return &pb.ActionResult{
		Success:  exitCode == 0,
		ExitCode: exitCode,
		Stdout:   string(stdout),
		Stderr:   stderr,
	}, nil
}

func (h *Handler) ResetWorktree(ctx context.Context, req *pb.WorktreeCleanupRequest) (*pb.Status, error) {
	var err error
	if req.HardRemove {
		err = h.mgr.DestroyWorktree(req.WorktreeId)
	} else {
		err = h.mgr.ResetWorktree(req.WorktreeId)
	}

	if err != nil {
		return &pb.Status{Success: false, Message: err.Error()}, nil
	}

	return &pb.Status{Success: true, Message: "ok"}, nil
}
