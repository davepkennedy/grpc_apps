package main

import (
	"log"
	"net"
	//"fmt"

	"hello/internal"

	"golang.org/x/sync/errgroup"

	"github.com/soheilhy/cmux"
)

func main() {
	/*
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal(err)
	}

	m := cmux.New(listener)
	grpcListener := m.Match(cmux.HTTP2HeaderField("content-type", "application/grpc"))
	httpListener := m.Match(cmux.HTTP1Fast())

	g := new(errgroup.Group)
	g.Go(func() error { 
		defer fmt.Println("grpc server started")
		return internal.GrpcServe(grpcListener) 
	})
	g.Go(func() error { 
		defer fmt.Println("http server started")	
		return internal.HttpServe(httpListener) 
	})
	g.Go(func() error { return m.Serve() })

	log.Println("run server: ", g.Wait())
	*/
	// Create the listener
    l, err := net.Listen("tcp", ":8080")
    if err != nil {
        log.Fatal(err)
    }
    
    // Create a new cmux instance
    m := cmux.New(l)

    // Create a grpc listener first
    grpcListener := m.MatchWithWriters(cmux.HTTP2MatchHeaderFieldSendSettings("content-type", "application/grpc"))
    
    // All the rest is assumed to be HTTP
    httpListener := m.Match(cmux.Any())

    // Use an error group to start all of them
    g := errgroup.Group{}
    g.Go(func() error {
        return internal.GrpcServe(grpcListener)
    })
    g.Go(func() error {
        return internal.HttpServe(httpListener)
    })
    g.Go(func() error {
        return m.Serve()
    })

    // Wait for them and check for errors
    err = g.Wait()  
    if err != nil {
        log.Fatal(err)
    }
}