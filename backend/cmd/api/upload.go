package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// uploadSong은 음원 원본과 제목, 아티스트를 저장한다.
func uploadSong(db *sql.DB, w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 100<<20)
	if err := r.ParseMultipartForm(100 << 20); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			http.Error(w, `{"error":{"code":"RESOURCE_EXHAUSTED","message":"요청 크기가 너무 큽니다."}}`, http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, `{"error":{"code":"INVALID_ARGUMENT","message":"잘못된 업로드입니다."}}`, http.StatusBadRequest)
		return
	}
	defer r.MultipartForm.RemoveAll()
	title, artist := strings.TrimSpace(r.FormValue("title")), strings.TrimSpace(r.FormValue("artist"))
	source, header, err := r.FormFile("file")
	if err != nil || title == "" || artist == "" {
		if err == nil {
			source.Close()
		}
		http.Error(w, `{"error":{"code":"INVALID_ARGUMENT","message":"파일, 제목, 아티스트가 필요합니다."}}`, http.StatusBadRequest)
		return
	}
	defer source.Close()
	ext := strings.ToLower(filepath.Ext(header.Filename))
	if ext != ".wav" && ext != ".flac" && ext != ".mp3" && ext != ".ogg" {
		http.Error(w, `{"error":{"code":"INVALID_ARGUMENT","message":"지원하지 않는 형식입니다."}}`, http.StatusBadRequest)
		return
	}
	if err := os.MkdirAll("uploads", 0755); err != nil {
		http.Error(w, `{"error":{"code":"INTERNAL","message":"파일을 저장할 수 없습니다."}}`, 500)
		return
	}
	file, err := os.CreateTemp("uploads", "original-*")
	if err != nil {
		http.Error(w, `{"error":{"code":"INTERNAL","message":"파일을 저장할 수 없습니다."}}`, 500)
		return
	}
	name := file.Name()
	saved := false
	defer func() {
		if !saved {
			os.Remove(name)
		}
	}()
	_, err = io.Copy(file, source)
	closeErr := file.Close()
	if err != nil || closeErr != nil {
		http.Error(w, `{"error":{"code":"INTERNAL","message":"파일을 저장할 수 없습니다."}}`, 500)
		return
	}
	output, err := exec.CommandContext(r.Context(), "ffprobe", "-v", "error", "-select_streams", "a:0", "-show_entries", "stream=codec_name", "-show_entries", "format=format_name", "-of", "json", name).Output()
	var probe struct {
		Streams []struct {
			Codec string `json:"codec_name"`
		} `json:"streams"`
		Format struct {
			Name string `json:"format_name"`
		} `json:"format"`
	}
	if err != nil || json.Unmarshal(output, &probe) != nil || len(probe.Streams) == 0 || !strings.Contains(","+probe.Format.Name+",", ","+strings.TrimPrefix(ext, ".")+",") && !(ext == ".wav" && probe.Format.Name == "wav") {
		http.Error(w, `{"error":{"code":"INVALID_ARGUMENT","message":"읽을 수 없는 음원입니다."}}`, 400)
		return
	}
	id := strings.TrimPrefix(filepath.Base(name), "original-")
	_, err = db.ExecContext(r.Context(), "INSERT INTO songs (id, title, artist, status, original_path) VALUES ($1, $2, $3, 'UPLOADED', $4)", id, title, artist, name)
	if err != nil {
		http.Error(w, `{"error":{"code":"INTERNAL","message":"메타데이터를 저장할 수 없습니다."}}`, 500)
		return
	}
	saved = true
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"song_id": id, "status": "UPLOADED"})
}
