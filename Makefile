.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara900-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara900 demo

grafico:
	./bin/ara900 grafico assets/grafico.svg

serve:
	./bin/ara900 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara900 grafico /tmp/ara900-grafico-check.svg
	diff assets/grafico.svg /tmp/ara900-grafico-check.svg
	./bin/ara900 demo > /dev/null
	./bin/ara900 planejar exemplo/plano.json > /dev/null

clean:
	rm -f bin/.ara900-bin
