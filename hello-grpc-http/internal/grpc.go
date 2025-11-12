package internal

import (
	"fmt"
	"hello/api"
	"net"

	"context"

	"google.golang.org/grpc"
)

type grpcServer struct{
	api.UnimplementedHelloWorldServer
}

func (s *grpcServer) Greet(ctx context.Context, req *api.GreetRequest) (*api.GreetResponse, error) {
	fmt.Println("Handling gRPC Request")
	message := fmt.Sprintf("Hello, %s!", req.GetName())
	return &api.GreetResponse{Message: message}, nil
}

func GrpcServe(l net.Listener) error {
	s := grpc.NewServer()
	api.RegisterHelloWorldServer(s, &grpcServer{})

	return s.Serve(l)
}