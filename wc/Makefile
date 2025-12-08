
build:
	@go build -buildvcs=false -o ./bin/main

run: build
	@./bin/main

test1: build
	@./bin/main -l test.txt

test2: build
	@./bin/main -c test.txt

test3: build
	@./bin/main -w test.txt

test4: build
	@./bin/main -m test.txt

test5: build
	@./bin/main test.txt

test6: build
	@./bin/main -h

test7: build
	@cat test.txt | ./bin/main -l

test8: build
	@cat test.txt | ./bin/main -c