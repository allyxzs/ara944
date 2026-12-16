.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara944-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara944 demo

grafico:
	./bin/ara944 grafico assets/grafico.svg

serve:
	./bin/ara944 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara944 grafico /tmp/ara944-grafico-check.svg
	diff assets/grafico.svg /tmp/ara944-grafico-check.svg
	./bin/ara944 demo > /dev/null
	./bin/ara944 analisar exemplo/amostra.json > /dev/null

clean:
	rm -f bin/.ara944-bin
