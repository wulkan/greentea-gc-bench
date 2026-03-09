COUNT ?= 15

.PHONY: bench compare clean

bench:
	go test -bench=. -benchmem -count=$(COUNT) > green-default.txt
	GOEXPERIMENT=nogreenteagc go test -bench=. -benchmem -count=$(COUNT) > old-default.txt
	GOMAXPROCS=1 go test -bench=. -benchmem -count=$(COUNT) > green-controlled.txt
	GOMAXPROCS=1 GOEXPERIMENT=nogreenteagc go test -bench=. -benchmem -count=$(COUNT) > old-controlled.txt

compare:
	@echo "Default runtime comparison"
	benchstat old-default.txt green-default.txt
	@echo
	@echo "Controlled runtime comparison"
	benchstat old-controlled.txt green-controlled.txt

clean:
	rm -f *.txt
