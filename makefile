test: all run

run: ./build/kolibripad
	echo "abcdefg" | ./build/kolibripad enc -p "ABCDEFG"

all: go_build

go_build: go.mod go.sum src/kolibripad.go src/cmd/root.go src/cmd/encrypt.go src/cmd/decrypt.go src/cmd/convert.go src/otp/main.go src/otp/encryption.go src/otp/decryption.go src/otp/conversion.go src/otp/input.go
	mkdir -p ./build/
	cd ./src/ && go build -o ../build/kolibripad .

