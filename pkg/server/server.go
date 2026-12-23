package server

import (
	"net/http"

	"github.com/Unych/TODO-project/pkg/api"
)

func Run(port string) error {
	mux := http.NewServeMux()
	api.Init(mux)
	mux.Handle("/", http.FileServer(http.Dir("./web")))
	return http.ListenAndServe(":"+port, mux)
}
