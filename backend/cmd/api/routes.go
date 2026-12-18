package main

import "net/http"

// newRouter는 API와 프론트엔드 정적 파일의 경로를 등록한다.
func newRouter() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/uploads", uploadOriginal)
	mux.Handle("/", http.FileServer(http.Dir("../frontend")))
	return mux
}
