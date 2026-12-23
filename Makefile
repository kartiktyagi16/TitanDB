.PHONY: build check test fmt bench
build:
	go build -o bin/titan ./cmd/titan
fmt:
	go fmt ./...
test:
	go test ./...
check: fmt
	go vet ./...
	go test -race ./...
bench:
	go test -run '^$$' -bench . -benchmem ./internal/kv

.PHONY: console ui cluster smoke compare mac
console:
	go build -o bin/console ./cmd/console
ui: console
	cd web && npm ci --no-audit --no-fund && npm run build
cluster: build
	python3 scripts/cluster.py
smoke: build
	python3 scripts/cluster.py --test
	python3 scripts/cluster.py --size 5 --test
compare:
	sh scripts/measure.sh
mac:
	GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -o bin/titan-mac ./cmd/titan
	GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -o bin/console-mac ./cmd/console

.PHONY: demo
demo: build console
	@test -f web/dist/index.html || $(MAKE) ui
	python3 scripts/cluster.py --console
