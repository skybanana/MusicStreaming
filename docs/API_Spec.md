# REST API 명세

## 공통 사항

| 항목 | 내용 |
| --- | --- |
| 범위 | 계정, 음원 업로드·목록·검색·재생, 작업 상태, 재생 이벤트·위치 및 통계 |
| 구현 상태 | 이 문서의 목표 API는 계획 단계다. 현재 구현된 API는 마지막 표를 참고한다. |
| 기본 경로 | `/api` |
| 형식 | 별도 표시가 없으면 요청과 응답은 UTF-8 JSON. 업로드는 `multipart/form-data`, 음원은 바이너리 |
| 인증 | 로그인 후 서버가 발급하는 HttpOnly 세션 쿠키 사용. 인증 필요 API는 해당 쿠키를 전송한다. HTTPS 환경에서는 Secure 쿠키를 사용한다. |
| 식별자와 시간 | ID는 불투명한 문자열. 시각은 UTC의 RFC 3339 문자열. 재생 위치는 초 단위 숫자 |
| 오류 본문 | `{"error":{"code":"NOT_FOUND","message":"대상을 찾을 수 없습니다."}}`. 내부 경로와 민감 정보는 반환하지 않는다. |

| HTTP 상태 | 의미 |
| --- | --- |
| `400` | 필수 값 누락 또는 잘못된 요청 (`INVALID_ARGUMENT`) |
| `401` | 로그인 필요 또는 로그인 실패 (`UNAUTHENTICATED`) |
| `403` | 접근 권한 없음 (`FORBIDDEN`) |
| `404` | 대상 없음 (`NOT_FOUND`) |
| `409` | 중복 계정·음원 또는 재생 준비가 되지 않음 (`CONFLICT`) |
| `413` | 요청 크기 초과 (`RESOURCE_EXHAUSTED`) |
| `500` | 서버 내부 오류 (`INTERNAL`) |
| `503` | 작업 접수 또는 이벤트 발행에 필요한 서비스 이용 불가 (`UNAVAILABLE`) |

## API 목록

| 기능 | 메서드와 경로 | 인증 |
| --- | --- | --- |
| 회원가입 | `POST /api/users` | 불필요 |
| 로그인 | `POST /api/sessions` | 불필요 |
| 로그아웃 | `DELETE /api/sessions/current` | 필요 |
| 내 계정 | `GET /api/users/me` | 필요 |
| 음원 목록 | `GET /api/songs` | 불필요 |
| 음원 검색 | `GET /api/songs/search` | 불필요 |
| 음원 업로드 | `POST /api/songs` | 필요 |
| 업로드 상태 | `GET /api/upload-jobs/{job_id}` | 필요, 업로드한 사용자 |
| 음원 재생 | `GET /api/songs/{id}/audio` | 불필요 |
| HLS 재생목록과 세그먼트 | `GET /api/songs/{id}/hls/{file}` | 불필요 |
| 재생 이벤트 및 위치 전송 | `POST /api/events` | 재생 위치는 필요, 나머지는 선택 |
| 최근 재생 목록 | `GET /api/users/me/recent-plays` | 필요 |
| 곡별 재생 통계 | `GET /api/stats/songs` | 불필요 |

## 계정과 세션

| 항목 | 요청과 응답 |
| --- | --- |
| `POST /api/users` | 요청 `{"email":"listener@example.com","password":"비밀번호","display_name":"Listener"}`. 성공 `201 Created`, `{"id":"user-id","email":"listener@example.com","display_name":"Listener"}`. 가입만 수행하며 로그인은 별도로 요청한다. 이메일 중복은 `409`. |
| `POST /api/sessions` | 요청 `{"email":"listener@example.com","password":"비밀번호"}`. 성공 `200 OK`, `{"user":{"id":"user-id","email":"listener@example.com","display_name":"Listener"}}` 및 세션 쿠키. 인증 실패는 `401`. |
| `DELETE /api/sessions/current` | 현재 세션을 무효화하고 쿠키를 만료. 성공 `204 No Content`. |
| `GET /api/users/me` | 성공 `200 OK`, `{"id":"user-id","email":"listener@example.com","display_name":"Listener"}`. 비밀번호는 응답하지 않는다. |

## 음원 목록과 검색

| 항목 | 요청과 응답 |
| --- | --- |
| `GET /api/songs` | 성공 `200 OK`. 곡 목록을 배열로 반환: `[{"id":"song-id","title":"Test song","artist":"Test artist","duration_seconds":247.5}]`. 길이는 초 단위다. READY 상태이면서 제목, 아티스트, 재생 파일 경로와 유효한 길이가 있는 곡만 반환하며 곡이 없으면 `[]`. 동일한 원본 파일은 조건을 만족하는 곡 중 생성 시각과 ID 순서로 한 곡만 표시한다. |
| `GET /api/songs/search?q={검색어}` | 필수 쿼리 `q`로 제목 또는 아티스트를 검색. 성공 `200 OK`, 목록과 같은 형태의 배열. 결과가 없으면 `[]`, 빈 검색어는 `400`. 검색 인덱스의 비동기 반영으로 최신 변경이 즉시 보이지 않을 수 있다. |
| `status` | `UPLOADED`, `PROCESSING`, `READY`, `FAILED` 중 하나. `READY`만 재생 가능. |

## 음원 업로드

| 항목 | 내용 |
| --- | --- |
| 메서드와 경로 | `POST /api/songs` |
| 요청 형식 | `multipart/form-data`. `file`은 필수이며 선택 필드 `title`, `artist`는 파일 태그보다 우선한다. 생략한 값은 파일 메타데이터에서 읽는다. |
| 메타데이터 누락 | 제목이나 아티스트가 없으면 `400`과 `{"error":{"code":"MISSING_METADATA","message":"없는 곡 정보를 입력해 주세요."},"title":"찾은 제목 또는 빈 문자열","artist":"찾은 아티스트 또는 빈 문자열"}`을 반환한다. 누락된 값을 입력받아 파일과 함께 다시 전송한다. |
| 지원 형식 | WAV, FLAC, MP3, OGG. 확장자나 Content-Type만 신뢰하지 않고 파일 내용을 확인한다. 지원하지 않거나 읽을 수 없는 파일은 `400`을 반환한다. |
| 파일 제한 | 요청 전체 최대 100 MiB. multipart 오버헤드 포함 |
| 성공 | 원본 수신과 작업 접수 후 변환을 기다리지 않고 `202 Accepted`, `{"job_id":"job-id","song_id":"song-id","status":"UPLOADED"}` |
| 실패 | 잘못된 요청 `400`, 크기 초과 `413`, 저장 실패 `500`, 작업 접수 불가 `503`. 접수 실패 시 부분 파일을 정리한다. |
| 중복 | 원본 파일의 SHA-256 해시가 기존 곡과 같으면 `409 Conflict`, `{"error":{"code":"DUPLICATE_SONG","message":"이미 업로드된 음원 파일입니다."}}`을 반환한다. 파일 내용이 달라진 같은 곡은 구분하지 못한다. |
| 재시도 | 응답을 받지 못한 뒤 동일 파일을 재시도하면 기존 접수 여부에 따라 `409`가 반환될 수 있다. |

## 업로드 상태 조회

| 항목 | 내용 |
| --- | --- |
| 메서드와 경로 | `GET /api/upload-jobs/{job_id}`. 클라이언트는 `READY` 또는 `FAILED`까지 주기적으로 조회 |
| 진행 예시 | `200 OK`, `{"job_id":"job-id","song_id":"song-id","status":"PROCESSING","completed_stage":"ORIGINAL_SAVED","error":null}` |
| 완료 예시 | `200 OK`, `{"job_id":"job-id","song_id":"song-id","status":"READY","completed_stage":"REGISTERED","error":null}` |
| 실패 예시 | `200 OK`, `{"job_id":"job-id","song_id":"song-id","status":"FAILED","completed_stage":"ORIGINAL_SAVED","error":{"stage":"TRANSCODED","code":"TRANSCODING_FAILED","message":"음원 변환에 실패했습니다."}}` |
| 상태 전이 | `UPLOADED` → `PROCESSING` → `READY` 또는 처리 중 `FAILED`. 실패 시 마지막 성공 단계가 유지된다. |
| 조회 특성 | `completed_stage`는 마지막 완료 단계이며 없으면 `null`. 조회 사이에 여러 단계가 완료될 수 있다. `error`는 실패하지 않았으면 `null`. |
| 오류 | 존재하지 않는 작업은 `404`, 다른 사용자의 작업은 `403`. |

| 순서 | `completed_stage` | 완료 의미 |
| --- | --- | --- |
| 1 | `ORIGINAL_SAVED` | 음원 원본 저장 |
| 2 | `TRANSCODED` | AAC/M4A 변환 및 결과 확인 |
| 3 | `METADATA_SAVED` | 곡과 파일 메타데이터 저장 |
| 4 | `REGISTERED` | 곡 목록에 등록 |

## 음원 재생

| 항목 | 내용 |
| --- | --- |
| 메서드와 경로 | `GET /api/songs/{id}/audio` |
| 전체 응답 | `200 OK`, `Content-Type: audio/mp4`와 AAC/M4A 파일 본문. `READY`인 곡만 제공한다. |
| 부분 응답 | 유효한 `Range` 요청에 `206 Partial Content`, `Content-Range`, `Content-Length`, `Accept-Ranges: bytes`와 해당 바이트를 반환한다. |
| 오류 | 곡이 없으면 `404`, 준비되지 않았으면 `409`, 만족할 수 없는 Range는 `416 Range Not Satisfiable`와 `Content-Range: bytes */전체크기`. |

## 재생 이벤트와 최근 재생 위치

| 항목 | 내용 |
| --- | --- |
| 메서드와 경로 | `POST /api/events` |
| 공통 요청 | `{"event_id":"event-id","song_id":"song-id","type":"play_started","session_id":"session-id","occurred_at":"2026-01-01T12:00:00Z"}`. 이벤트 ID와 재생 세션 ID는 클라이언트가 생성하고 재전송 시 동일한 이벤트 ID를 사용한다. |
| 재생 위치 요청 | `{"event_id":"event-id","song_id":"song-id","type":"play_position","session_id":"session-id","occurred_at":"2026-01-01T12:01:00Z","position_seconds":60}`. 로그인 필수이며 사용자 ID는 세션에서 확인한다. |
| 성공 | 이벤트 발행 후 `202 Accepted`, `{"event_id":"event-id"}`. 저장과 집계는 비동기로 진행되므로 조회에 지연이 생길 수 있다. |
| 실패 | 형식·유형 오류는 `400`, 곡이 없으면 `404`, 이벤트 발행 불가는 `503`. |
| 중복과 순서 | 동일 이벤트 ID 재전송은 한 번만 반영한다. 위치는 사용자·곡별 `occurred_at`이 최신인 이벤트를 적용하며, 동일 시각은 서버가 먼저 처리한 이벤트를 유지한다. 기기 시계 차이와 네트워크 유실로 실제 마지막 위치와 다를 수 있다. |
| 위치 전송 시점 | 재생 중 주기적으로, 일시정지·탐색 완료·다른 곡 선택 시 전송한다. 페이지 종료 시 전송은 유실될 수 있다. |
| 최근 재생 조회 | `GET /api/users/me/recent-plays`는 로그인 사용자의 최근 재생 목록을 최신 위치 갱신 순으로 반환. `200 OK`, `[{"song_id":"song-id","title":"Test song","artist":"Test artist","position_seconds":60,"updated_at":"2026-01-01T12:01:00Z"}]`. 없으면 `[]`. |

| 이벤트 유형 | 의미 |
| --- | --- |
| `play_started` | 브라우저 `playing` 이벤트를 기준으로 재생 시작 |
| `play_completed` | 브라우저 `ended` 이벤트를 기준으로 재생 완료 |
| `play_skipped` | 곡이 끝나기 전에 사용자가 다른 곡을 선택. 일시정지·탐색은 제외 |
| `play_position` | 사용자의 곡 재생 위치. `position_seconds` 필수 |

## 재생 통계

| 항목 | 내용 |
| --- | --- |
| 메서드와 경로 | `GET /api/stats/songs` |
| 성공 | `200 OK`, `[{"song_id":"song-id","play_started":10,"play_completed":7,"play_skipped":2}]`. 결과가 없으면 `[]`. |
| 집계 특성 | Kafka 이벤트를 비동기로 집계한다. 집계 지연과 클라이언트 이벤트 유실이 가능하며 정산을 위한 정확한 청취 기록이 아니다. |

## 현재 구현된 API

| 항목 | 내용 |
| --- | --- |
| 경로 | `POST /api/songs`, `GET /api/songs`, `GET /api/songs/{id}/audio`, `GET /api/songs/{id}/hls/{file}`, `GET /api/upload-jobs/{job_id}` |
| 업로드 요청 | `multipart/form-data`에 `file`과 필요한 경우 `title`, `artist` 전송. 파일 태그에 없는 항목은 입력받아 재전송한다. WAV, FLAC, MP3, OGG를 지원하며 요청 전체 최대 100 MiB |
| 업로드 성공 | `202 Accepted`, `{"job_id":"song-id","song_id":"song-id","status":"UPLOADED"}`. 현재 작업 ID와 곡 ID는 같다. |
| 작업 접수 | PostgreSQL에 작업을 저장하면 202를 반환한다. RabbitMQ가 일시적으로 중단되어도 DB에 대기 작업을 보관하고 연결 복구 후 발행하므로, 위 목표 계약의 메시지 브로커 장애 시 503과 다르다. |
| 범위 | 내부 워커가 AAC/M4A로 변환하고 결과를 검증한 뒤 READY 또는 FAILED를 기록한다. 상태 조회, 목록 조회와 READY 파일 재생을 제공한다. 계정, 검색 및 집계는 아직 구현되지 않았다. |

HLS 재생목록 경로는 `/api/songs/{id}/hls/index.m3u8`이며 `application/vnd.apple.mpegurl`로 반환한다. 재생목록에 기재된 `segment0.ts` 등의 세그먼트는 같은 디렉터리에서 `video/mp2t`로 제공한다. 곡이 준비되지 않으면 `409`, 곡 또는 HLS 파일이 없으면 `404`를 반환한다. 기존 웹 플레이어는 M4A를 사용한다.
