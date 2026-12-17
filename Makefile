.PHONY: test lint demo

RUN = go run ./plugin/scripts

test:
	test -z "$$(gofmt -l plugin tests examples)"
	go vet ./...
	cd examples/clinic && go vet ./...
	go test ./...

lint:
	claude plugin validate ./plugin --strict
	claude plugin validate . --strict

# billing and reports clash on purpose, so -fail exits 1 there.
demo:
	$(RUN) examples/clinic
	$(RUN) -log examples/logs/clinic.txt examples/clinic
	$(RUN) -fail -pkgs "./booking ./export ./patients ./money" examples/clinic
