.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara509-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara509 demo

grafico:
	./bin/ara509 grafico assets/grafico.svg

serve:
	./bin/ara509 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara509 grafico /tmp/ara509-grafico-check.svg
	diff assets/grafico.svg /tmp/ara509-grafico-check.svg
	./bin/ara509 demo > /dev/null
	./bin/ara509 organizar exemplo/maternidade.json > /dev/null

clean:
	rm -f bin/.ara509-bin
