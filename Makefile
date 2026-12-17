.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1092-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1092 demo
grafico:
	./bin/ara1092 grafico assets/grafico.svg
serve:
	./bin/ara1092 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1092 grafico /tmp/ara1092-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1092-grafico-check.svg
	./bin/ara1092 demo > /dev/null
	./bin/ara1092 map exemplo/bairros.json > /dev/null
clean:
	rm -f bin/.ara1092-bin
