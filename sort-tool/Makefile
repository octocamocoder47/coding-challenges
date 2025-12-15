
build:
	@go build -buildvcs=false -o ./bin/main

run: build
	@./bin/main

test1: build
	@./bin/main words.txt | uniq | head -n5

test10: build
	@./bin/main test.txt | uniq | head -n5
