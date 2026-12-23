# MusicStreaming

Go를 이용해 음원 업로드부터 변환, 저장, 재생까지의 흐름을 직접 구현하는 학습용 프로젝트입니다.

미디어 처리와 전송, 메시지 큐를 이용한 비동기 작업, 부하 테스트를 경험을 목표로 합니다.

[![데모 바로가기](https://img.shields.io/badge/데모-바로가기-blue)](http://3.39.43.223:18080/)

## 주요 기능

- **음원 업로드**: WAV, FLAC, MP3, OGG 음원을 업로드하고 변환 상태를 확인합니다.
- **음악 재생**: 변환된 음원을 웹 플레이어에서 HLS로 재생하고 재생 위치를 이동합니다.

## 아키텍처

### 음원 업로드

```mermaid
flowchart LR
    Browser[웹 클라이언트] -->|음원 업로드 및 상태 조회| API[Go HTTP API]
    Manager[로컬 업로드 관리 화면] -->|음원 업로드| API
    API -->|곡 및 작업 상태 기록·조회| DB[(PostgreSQL)]
    API -->|원본 저장| Files[(파일 시스템)]
    DB -->|발행 대기 작업 조회| Worker[Go 내부 워커]
    Worker -->|작업 발행| Queue[RabbitMQ]
    Queue -->|작업 전달| Worker
    Worker -->|상태 갱신| DB
    Worker -->|변환 및 검증| FFmpeg[FFmpeg / ffprobe]
    FFmpeg <-->|원본 읽기 및 변환 파일 저장| Files
```

### 음악 재생

```mermaid
flowchart LR
    Browser[웹 플레이어] -->|곡 목록 및 HLS 파일 요청| API[Go HTTP API]
    API -->|곡 정보 및 재생 준비 상태 조회| DB[(PostgreSQL)]
    API -->|재생목록 및 세그먼트 읽기| Files[(파일 시스템)]
    API -->|곡 목록 및 HLS 파일 응답| Browser
```

## 기술 스택

| 영역        | 기술                          | 용도                                           |
| ----------- | ----------------------------- | ---------------------------------------------- |
| 백엔드      | Go, 표준 `net/http`, pgx      | HTTP API, 정적 파일 제공, DB 연결 및 내부 워커 |
| 프런트엔드  | HTML, CSS, TypeScript, hls.js | 곡 목록과 웹 플레이어, 음악 HLS 재생           |
| 미디어 처리 | FFmpeg, ffprobe               | 음원 변환, HLS 생성 및 변환 결과 확인          |
| 데이터 저장 | PostgreSQL, 로컬 파일 시스템  | 곡 메타데이터, 원본 및 변환 파일 저장          |
| 작업 큐     | RabbitMQ                      | 변환 작업 큐                                   |
| 개발 환경   | Docker Compose                | 애플리케이션과 의존 서비스 실행                |
| 테스트      | Go test, Vitest, k6           | 기능 검사와 HLS 재생 부하 실험                 |
