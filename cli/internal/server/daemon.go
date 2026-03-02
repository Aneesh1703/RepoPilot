package server

import (
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	pb "repopilot/cli/internal/proto"
	"repopilot/cli/internal/sandbox"

	"google.golang.org/grpc"
)

type Daemon struct {
	port    int
	mgr     *sandbox.Manager
	grpcSrv *grpc.Server
}

func NewDaemon(port int, mgr *sandbox.Manager) *Daemon {
	return &Daemon{
		port: port,
		mgr:  mgr,
	}
}

// Start boots the gRPC server and blocks until shutdown signal.
func (d *Daemon) Start() error {
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", d.port))
	if err != nil {
		return fmt.Errorf("failed to listen on port %d: %w", d.port, err)
	}

	d.grpcSrv = grpc.NewServer()
	handler := NewHandler(d.mgr)
	pb.RegisterEnvironmentServer(d.grpcSrv, handler)

	// Graceful shutdown on SIGINT/SIGTERM
	go d.handleShutdown()

	log.Printf("repopilot daemon listening on :%d", d.port)
	return d.grpcSrv.Serve(lis)
}

func (d *Daemon) handleShutdown() {
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	log.Println("shutting down daemon...")

	// Tear down all active worktrees
	if err := d.mgr.Shutdown(); err != nil {
		log.Printf("warning: shutdown cleanup error: %v", err)
	}

	d.grpcSrv.GracefulStop()
	log.Println("daemon stopped.")
}
