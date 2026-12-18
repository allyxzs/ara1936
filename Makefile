.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1936-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1936 demo
grafico:
	./bin/ara1936 grafico assets/grafico.svg
serve:
	./bin/ara1936 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1936 grafico /tmp/ara1936-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1936-grafico-check.svg
	./bin/ara1936 demo > /dev/null
	./bin/ara1936 prep exemplo/week.json > /dev/null
clean:
	rm -f bin/.ara1936-bin
