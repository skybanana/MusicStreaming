package main

import (
	"log"
	"net/http"
)

// main은 HTTP 서버를 실행한다.
func main() {
	log.Println("서버 주소: http://localhost:18080")
	log.Fatal(http.ListenAndServe(":18080", newRouter()))
}
