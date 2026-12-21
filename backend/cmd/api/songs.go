package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"os"
)

type song struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Artist string `json:"artist"`
	Status string `json:"status"`
}

// listSongs는 저장된 곡과 처리 상태를 반환한다.
func listSongs(db *sql.DB, w http.ResponseWriter, r *http.Request) {
	rows, err := db.QueryContext(r.Context(), "SELECT id, title, artist, status FROM (SELECT id, title, artist, status, created_at, row_number() OVER (PARTITION BY original_sha256 ORDER BY (status = 'READY') DESC, created_at, id) AS position FROM songs) ranked WHERE position = 1 ORDER BY created_at, id")
	if err != nil {
		http.Error(w, `{"error":{"code":"INTERNAL","message":"곡을 조회할 수 없습니다."}}`, 500)
		return
	}
	defer rows.Close()
	songs := []song{}
	for rows.Next() {
		var s song
		if err := rows.Scan(&s.ID, &s.Title, &s.Artist, &s.Status); err != nil {
			http.Error(w, `{"error":{"code":"INTERNAL","message":"곡을 조회할 수 없습니다."}}`, 500)
			return
		}
		songs = append(songs, s)
	}
	if rows.Err() != nil {
		http.Error(w, `{"error":{"code":"INTERNAL","message":"곡을 조회할 수 없습니다."}}`, 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(songs)
}

// songAudio는 준비된 곡의 재생 파일을 Range 요청을 지원해 반환한다.
func songAudio(db *sql.DB, w http.ResponseWriter, r *http.Request) {
	var status string
	var path sql.NullString
	err := db.QueryRowContext(r.Context(), "SELECT status, audio_path FROM songs WHERE id = $1", r.PathValue("id")).Scan(&status, &path)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, `{"error":{"code":"NOT_FOUND","message":"곡을 찾을 수 없습니다."}}`, 404)
		return
	}
	if err != nil {
		http.Error(w, `{"error":{"code":"INTERNAL","message":"곡을 조회할 수 없습니다."}}`, 500)
		return
	}
	if status != "READY" {
		http.Error(w, `{"error":{"code":"CONFLICT","message":"재생 준비가 되지 않았습니다."}}`, 409)
		return
	}
	file, err := os.Open(path.String)
	if err != nil {
		http.Error(w, `{"error":{"code":"INTERNAL","message":"파일을 읽을 수 없습니다."}}`, 500)
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		http.Error(w, `{"error":{"code":"INTERNAL","message":"파일을 읽을 수 없습니다."}}`, 500)
		return
	}
	w.Header().Set("Content-Type", "audio/mp4")
	http.ServeContent(w, r, info.Name(), info.ModTime(), file)
}
