.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara152-bin .

test:
	go vet ./...
	go test ./... -count=1 -v

demo:
	./bin/ara152 demo

grafico:
	./bin/ara152 grafico assets/grafico.svg

serve:
	./bin/ara152 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara152 grafico /tmp/ara152-grafico-check.svg
	diff assets/grafico.svg /tmp/ara152-grafico-check.svg
	./bin/ara152 demo > /dev/null
	./bin/ara152 estudo exemplo/pedido.json > /dev/null

clean:
	rm -f bin/.ara152-bin
