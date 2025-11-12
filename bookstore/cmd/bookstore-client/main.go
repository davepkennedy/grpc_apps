package main

import (
	"context"
	"davepkennedy.github.io/bookstore/api"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	cred := grpc.WithTransportCredentials(insecure.NewCredentials())
	conn, err := grpc.Dial("localhost:50051", cred)
	if err != nil {
		panic(err)
	}
	defer conn.Close()
	ctx := context.Background()
	client := api.NewBookstoreClient(conn)

	author := api.Author{
		FirstName: "Steve",
		LastName: "Bookman",
	}
	bookRequest := api.AddBookRequest {
		Title: "How books are made",
		Authors: []*api.Author{&author},
	}

	response, err := client.AddBook(ctx, &bookRequest)
	if err != nil {
		panic(err)
	}
	println("Added book with ID: %s", response.Book.Id)

	listResponse, err := client.ListBooks(ctx, &api.ListBooksRequest{})
	if err != nil {
		panic(err)
	}
	for _, book := range listResponse.Books {
		println("Book ID: %s, Title: %s", book.Id, book.Title)
	}
}