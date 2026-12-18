.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1524-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1524 demo
grafico:
	./bin/ara1524 grafico assets/grafico.svg
serve:
	./bin/ara1524 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1524 grafico /tmp/ara1524-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1524-grafico-check.svg
	./bin/ara1524 demo > /dev/null
	./bin/ara1524 plan exemplo/familia.json > /dev/null
clean:
	rm -f bin/.ara1524-bin
