package server

import (
	"context"
	"davepkennedy.github.io/bookstore/api"
)

func (s *Server) ListBooks(_ context.Context, req *api.ListBooksRequest) (*api.ListBooksResponse, error) {
	return &api.ListBooksResponse{
		Books: []*api.Book{
			{
				Id:     "book-1234",
				Title:  "The Great Book",
				Authors: []*api.Author{
					&api.Author{FirstName: "John", LastName: "Doe"},
				},
			},
			{
				Id:     "book-5678",
				Title:  "Another Great Book",
				Authors: []*api.Author{
					&api.Author{FirstName: "Jane", LastName: "Smith"},
				},
			},
		},
	}, nil
}
	