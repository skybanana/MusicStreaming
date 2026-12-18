# Music Streaming

## 로컬 원본 업로드

Node.js와 Go를 설치한 후 PowerShell에서 실행합니다.

```powershell
cd frontend
npm install
npm run build
cd ../backend
go run ./cmd/api
```

`http://localhost:18080/upload.html`에서 WAV 파일을 끌어 놓거나 선택합니다. 원본은 서버 실행 디렉터리의 `uploads/`에 서버가 생성한 이름으로 저장됩니다. 위 명령을 사용하면 `backend/uploads/`입니다. 업로드 요청 전체 크기는 100 MiB로 제한하며 WAV 헤더를 확인합니다.

`POST /api/uploads`는 `multipart/form-data`의 `file` 필드를 받으며, 성공 시 HTTP 201과 `{"id":"original-...wav"}`를 반환합니다. 이 단계에서는 곡 메타데이터, 변환, 목록과 재생을 제공하지 않습니다.

## 백엔드 구조

`backend/cmd/api/main.go`는 서버를 실행하고, `routes.go`는 API와 정적 파일 경로를 등록합니다. 업로드 요청 처리는 `upload.go`에 둡니다. API를 추가할 때는 기능별 파일에 핸들러를 작성하고 `routes.go`에 경로를 등록합니다. 현재는 표준 라이브러리만으로 충분하므로 별도의 라우팅 프레임워크나 계층을 두지 않습니다.

백엔드 테스트는 `backend` 디렉터리에서 `go test ./...`로 실행합니다.
