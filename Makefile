.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1604-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1604 demo
grafico:
	./bin/ara1604 grafico assets/grafico.svg
serve:
	./bin/ara1604 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1604 grafico /tmp/ara1604-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1604-grafico-check.svg
	./bin/ara1604 demo > /dev/null
	./bin/ara1604 balance exemplo/equacao.json > /dev/null
clean:
	rm -f bin/.ara1604-bin
