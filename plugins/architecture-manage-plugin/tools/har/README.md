# Architecture Manage의 ADR CLI

이 디렉터리는 Go 모듈과 내장 SQLite 스키마의 배포 원본이다. 프로젝트의 문서와 개인 DB를 복사할 필요가 없다. 빌드와 테스트에는 Go 1.25와 Git이 필요하다. 플러그인 루트에서 다음 명령을 실행한다.

```sh
cd tools/har
go vet ./...
CGO_ENABLED=0 go test ./...
./build.sh
../../bin/har --doctor
```

빌드는 macOS Apple Silicon용 실행 파일과 의존성 고지를 [플러그인](../../README.md)의 bin 디렉터리에 함께 생성한다. 실행 파일에 로컬 소스 경로나 저장소 이력을 넣지 않는다. 테스트는 임시 저장소와 임시 DB에서 동작한다. 배포 시 두 파일과 양쪽 매니페스트의 버전, 변경 이력을 함께 확인한다.

마켓플레이스 저장소에서 배포를 준비할 때는 저장소 루트에서 `node scripts/validate-all.js`도 실행한다.
