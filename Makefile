build-app:
	mkdir -p Shroud.app/Contents/MacOS Shroud.app/Contents/Resources
	VERSION ?= dev
	go build -ldflags "-s -w -X main.Version=$(VERSION)" -o Shroud.app/Contents/MacOS/shroud ./cmd/shroud
	go build -o Shroud.app/Contents/MacOS/shroud ./cmd/shroud
	cp build/Info.plist Shroud.app/Contents/Info.plist
	cp build/Shroud.icns Shroud.app/Contents/Resources/Shroud.icns
	codesign --force --deep --sign - Shroud.app
	touch Shroud.app
