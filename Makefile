.phony: run
PORT=8080
run:
	go run main.go
stop:
	@fuser -k ${PORT}/tcp