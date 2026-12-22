package main

import (
	"database/sql"
	"net/http"
)

// newRouter는 API와 프론트엔드 정적 파일의 경로를 등록한다.
func newRouter(db *sql.DB) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/songs", func(w http.ResponseWriter, r *http.Request) { uploadSong(db, w, r) })
	mux.HandleFunc("GET /api/songs", func(w http.ResponseWriter, r *http.Request) { listSongs(db, w, r) })
	mux.HandleFunc("GET /api/songs/{id}/audio", func(w http.ResponseWriter, r *http.Request) { songAudio(db, w, r) })
	mux.HandleFunc("GET /api/songs/{id}/hls/{file}", func(w http.ResponseWriter, r *http.Request) { songHLS(db, w, r) })
	mux.HandleFunc("GET /api/upload-jobs/{id}", func(w http.ResponseWriter, r *http.Request) { getJob(db, w, r) })
	mux.Handle("/", http.FileServer(http.Dir("../frontend/dist/site")))
	return mux
}
