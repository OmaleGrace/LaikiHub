.PHONY: run dev test vet fmt build docker
run:    ; go run .
dev:    ; TEMPLATES_DIR=templates go run .
test:   ; go test -p 1 ./...
vet:    ; go vet ./...
fmt:    ; gofmt -w .
build:  ; CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o laikihub .
docker: ; docker build -t laikihub .
