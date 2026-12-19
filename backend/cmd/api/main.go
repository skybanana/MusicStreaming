package main

import (
	"errors"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
)

// main은 데이터베이스에 연결하고 HTTP 서버를 실행한다.
func main() {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatal(".env 파일을 읽을 수 없습니다: ", err)
	}
	config, err := pgx.ParseConfig(os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	if os.Getenv("DATABASE_URL") == "" {
		if value := os.Getenv("PG_HOST"); value != "" {
			config.Host = value
		}
		if value := os.Getenv("PG_PORT"); value != "" {
			port, err := strconv.ParseUint(value, 10, 16)
			if err != nil {
				log.Fatal("잘못된 PG_PORT")
			}
			config.Port = uint16(port)
		}
		if value := os.Getenv("PG_DATABASE"); value != "" {
			config.Database = value
		}
		if value := os.Getenv("PG_USER"); value != "" {
			config.User = value
		}
		if value := os.Getenv("PG_PASSWORD"); value != "" {
			config.Password = value
		}
	}
	db := stdlib.OpenDB(*config)
	defer db.Close()
	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}
	log.Println("서버 주소: http://localhost:18080")
	log.Fatal(http.ListenAndServe(":18080", newRouter(db)))
}
