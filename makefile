test: all run

run: ./build/kolibripad
	./build/kolibripad keygen

all: go_build

go_build: go.mod go.sum src/kolibripad.go src/cmd/root.go src/cmd/encrypt.go src/cmd/decrypt.go src/cmd/convert.go src/cmd/keygen.go src/otp/main.go src/otp/encryption.go src/otp/decryption.go src/otp/conversion.go src/otp/input.go src/otp/keygen.go
	mkdir -p ./build/
	cd ./src/ && go build -o ../build/kolibripad .

