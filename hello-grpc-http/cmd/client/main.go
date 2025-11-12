package main

import (
	"context"
	"fmt"
	"hello/api"

	"io"
	"net/http"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	address := "localhost:8080"
	grpcReturn, err := callGrpcServer(address)
	if err != nil {
		fmt.Println("gRPC failed:", err)
	}
	httpReturn, err := callHttpServer(address)
	if err != nil {
		fmt.Println("http failed:", err)
	}
	fmt.Printf("grpc: %s, http: %s\n", grpcReturn, httpReturn)
	//fmt.Printf("http: %s\n", httpReturn)
}

func callGrpcServer(address string) (string, error) {
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))

	if err != nil {
		return "", err
	}
	defer conn.Close()

	cli := api.NewHelloWorldClient(conn)
	r, err := cli.Greet(context.Background(), &api.GreetRequest{Name: "World"})
	if err != nil {
		return "", err
	}
	return r.Message, nil
}

func callHttpServer(address string) (string, error) {
	resp, err := http.Get(fmt.Sprintf("http://%s/ping/", address))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	content, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(content), nil
}