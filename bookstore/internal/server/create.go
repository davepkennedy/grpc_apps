package server

import (
	"context"
	"davepkennedy.github.io/bookstore/api"
)

func (s *Server) AddBook(_ context.Context, req *api.AddBookRequest) (*api.AddBookResponse, error) {
	return &api.AddBookResponse{
		Book: &api.Book{
			Id:     "book-1234",
			Title:  req.Title,
			Authors: req.Authors,
		},
	}, nil
}