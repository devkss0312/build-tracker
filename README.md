# Build Tracker

CI/CD 파이프라인의 빌드 결과를 기록하고 관리하기 위한 간단한 마이크로서비스입니다.

Git 커밋 해시, Docker 이미지 태그, 빌드 상태 등을 DB에 저장하고, REST API를 통해 빌드 정보를 생성, 조회, 수정, 삭제할 수 있도록 구성했습니다.

또한 GitHub Actions, GitLab CI 같은 실제 CI/CD 도구에서 커밋 발생 시 이 API를 자동 호출해 빌드 정보를 등록하거나 갱신할 수 있도록 확장 가능합니다.

이런 방식으로 CI/CD 흐름 전체를 하나의 기록 시스템으로 관리할 수 있는 서비스입니다.

---

## 🔧 기술 스택

- 언어: Golang 1.24.5
- 웹 프레임워크: Gin  
- ORM: GORM  
- 데이터베이스: MySQL 8.0  
- 개발 환경: Docker, Docker Compose  

---

## 🐳 실행 방법

Project 루트에서 해당 명령어를 사용하여 DB까지 한번에 실행시킬 수 있습니다.

```bash
docker-compose up --build
```

이 명령어로 다음이 실행됩니다:

- MySQL 8.0 데이터베이스
- Gin 기반 Golang REST API 서버

API 서버는 기본적으로 8080 포트, DB는 3306 에서 실행됩니다.

이미 해당 포트를 사용 중인 서비스가 있다면, 먼저 내려주고 실행해주세요


## 🔌 API 사용 예시 (curl)

### 1. 새로운 빌드 생성 (POST)

```bash
curl -X POST http://localhost:8080/builds \
  -H "Content-Type: application/json" \
  -d '{
    "commit_id": "abc123def456ghi789jkl012mno345pqr678stu9",
    "docker_tag": "ci-service:2.5.1",
    "status": "IN_PROGRESS",
    "start_time": "2025-08-07T14:00:00+09:00"
  }'
```

### 2. 빌드 조회 (GET)

```bash
curl http://localhost:8080/builds/1
```

### 3. 빌드 상태 수정 (PUT)
```bash
curl -X PUT http://localhost:8080/builds/1 \
  -H "Content-Type: application/json" \
  -d '{
    "status": "SUCCESS",
    "end_time": "2025-08-07T14:00:10+09:00"
  }'
```
### 4. 빌드 삭제 (DELETE)
```bash
curl -X DELETE http://localhost:8080/builds/1

```
## 🔌 실제 사용 예시(Gitlab Server 연동)

```yaml
stages:
  - build

build_and_notify:
  stage: build
  image: golang:1.21
  script:
    - echo "🔔 1. 빌드 시작 전 POST 요청으로 빌드 레코드 생성"

    - |
      RESPONSE=$(curl -s -X POST http://192.168.0.100:8080/builds \
        -H "Content-Type: application/json" \
        -d '{
          "commit_id": "'${CI_COMMIT_SHA}'",
          "docker_tag": "'${CI_PROJECT_NAME}:${CI_COMMIT_SHORT_SHA}'",
          "status": "IN_PROGRESS",
          "start_time": "'$(date -Iseconds)'"
        }')

      echo "🆔 POST 응답: $RESPONSE"
      BUILD_ID=$(echo $RESPONSE | jq -r '.id')

    - echo "🔨 2. 실제 Go 앱 빌드 시작"
    - go mod tidy
    - go build -o main .

    - echo "✅ 3. 빌드 성공 → 상태 SUCCESS로 업데이트"
    - |
      curl -s -X PUT http://192.168.0.100:8080/builds/$BUILD_ID \
        -H "Content-Type: application/json" \
        -d '{
          "status": "SUCCESS",
          "end_time": "'$(date -Iseconds)'"
        }'
  only:
    - main
```
🔁 전체 흐름 요약
1. GitLab 서버에 커밋이 push되면

2. POST 요청을 통해 빌드 레코드를 생성하고

3. Go 애플리케이션을 빌드한 뒤

4. 빌드가 성공하면 PUT 요청을 통해 상태를 SUCCESS로 업데이트합니다
---

## 💡 AI 도구 사용 내역

- AI 도구 사용 내역
본 프로젝트는 ChatGPT를 활용하여 개발되었으며, 사용 내역은 아래 링크로 확인하실 수 있습니다.

https://chatgpt.com/share/6894cb20-0acc-8011-abf9-6c12031b6964

---