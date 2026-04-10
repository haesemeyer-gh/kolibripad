test: all run

run: ./build/kolibripad
	./build/kolibripad enc
	./build/kolibripad dec

all: go_build

go_build: go.mod go.sum src/kolibripad.go src/cmd/root.go src/cmd/encrypt.go src/cmd/decrypt.go src/otp/main.go src/otp/encrypt.go src/otp/decrypt.go
	mkdir -p ./build/
	cd ./src/ && go build -o ../build/kolibripad .

