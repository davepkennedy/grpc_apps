package internal

import (
	"fmt"
	"net"
	"net/http"
)

func HttpServe(l net.Listener) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/ping/", func(w http.ResponseWriter, _ *http.Request) {
	fmt.Println("Handling HTTP Request")
		w.Write([]byte("pong"))
	})

	s := &http.Server{Handler: mux}
	return s.Serve(l)
}