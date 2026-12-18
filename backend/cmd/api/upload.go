package main

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

// uploadOriginal은 WAV 원본을 로컬 디렉터리에 저장한다.
func uploadOriginal(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	r.Body = http.MaxBytesReader(w, r.Body, 100<<20)
	reader, err := r.MultipartReader()
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "multipart 파일이 필요합니다."})
		return
	}
	part, err := reader.NextPart()
	if err != nil || part.FormName() != "file" || part.FileName() == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "파일이 필요합니다."})
		return
	}
	defer part.Close()
	header := make([]byte, 12)
	if _, err = io.ReadFull(part, header); err != nil || string(header[:4]) != "RIFF" || string(header[8:]) != "WAVE" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "WAV 파일이 필요합니다."})
		return
	}
	if err = os.MkdirAll("uploads", 0755); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "파일을 저장할 수 없습니다."})
		return
	}
	file, err := os.CreateTemp("uploads", "original-*.wav")
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "파일을 저장할 수 없습니다."})
		return
	}
	name := file.Name()
	_, err = file.Write(header)
	if err == nil {
		_, err = io.Copy(file, part)
	}
	closeErr := file.Close()
	if err != nil || closeErr != nil {
		os.Remove(name)
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "파일을 저장할 수 없습니다. 크기 제한은 100MB입니다."})
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"id": filepath.Base(name)})
}
