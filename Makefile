.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1156-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1156 demo
grafico:
	./bin/ara1156 grafico assets/grafico.svg
serve:
	./bin/ara1156 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1156 grafico /tmp/ara1156-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1156-grafico-check.svg
	./bin/ara1156 demo > /dev/null
	./bin/ara1156 guide exemplo/perguntas.json > /dev/null
clean:
	rm -f bin/.ara1156-bin
