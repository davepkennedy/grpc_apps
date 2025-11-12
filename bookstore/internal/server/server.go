package server

import (
	"context"
	"fmt"
	"net"
	"strconv"

	"davepkennedy.github.io/bookstore/api"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"
)

type Server struct {
	api.UnimplementedBookstoreServer
}

func New () *Server {
	return &Server{}
}

func (s *Server) ListenAndServe(ctx context.Context, addr string, port int) error {
	listener, err := net.Listen("tcp", net.JoinHostPort(addr, strconv.Itoa(port)))
	if err != nil {
		return err
	}

	grpcServer := s.registerGRPCServer()

	errChan := make(chan error)
	g := errgroup.Group{}
	defer func() {
		err := g.Wait()
		if err != nil {
			errChan <- err
		}
		close(errChan)
	}()

	g.Go(func() error {
		err := grpcServer.Serve(listener)
		if err != nil {
			return err
		}
		return nil
	})

	select {
	case <-ctx.Done():
		fmt.Println(("Shutting down grpc server"))
	case err = <- errChan:
		fmt.Printf("grpc server error: %s", err)
	}
	grpcServer.GracefulStop()
	_ = listener.Close()
	return nil
}

func (s *Server) registerGRPCServer() *grpc.Server {
	grpcServer := grpc.NewServer()
	api.RegisterBookstoreServer(grpcServer, s)
	return grpcServer
}