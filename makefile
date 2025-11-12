build:
	@go build -o tui-notes .

run: build
	@./tui-notes