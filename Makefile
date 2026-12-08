.PHONY: web server run release android install-android clean

web:
	cd frontend && npm run build

server: web
	mkdir -p bin
	go build -trimpath -ldflags="-s -w" -o bin/emasync ./cmd/emasync

run: server
	./bin/emasync

release: web
	mkdir -p dist/release
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w -H=windowsgui" -o dist/release/EmaSync-Windows-amd64.exe ./cmd/emasync
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/release/EmaSync-Linux-amd64 ./cmd/emasync
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o dist/release/EmaSync-macOS-arm64 ./cmd/emasync
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/release/EmaSync-macOS-amd64 ./cmd/emasync

android:
	bash android/build.sh

install-android:
	bash android/build.sh --install

clean:
	rm -rf bin dist android/build internal/server/webdist/*
