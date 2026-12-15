.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara684-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara684 demo

grafico:
	./bin/ara684 grafico assets/grafico.svg

serve:
	./bin/ara684 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara684 grafico /tmp/ara684-grafico-check.svg
	diff assets/grafico.svg /tmp/ara684-grafico-check.svg
	./bin/ara684 demo > /dev/null
	./bin/ara684 validar exemplo/fluxo-exemplo.json > /dev/null
	./bin/ara684 repetir exemplo/fluxo-exemplo.json > /dev/null
	./bin/ara684 editar exemplo/fluxo-exemplo.json --duplicar clicar-entrar > /dev/null

clean:
	rm -f bin/.ara684-bin
