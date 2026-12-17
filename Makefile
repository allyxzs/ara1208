.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara1208-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara1208 demo

grafico:
	./bin/ara1208 grafico assets/grafico.svg

serve:
	./bin/ara1208 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara1208 grafico /tmp/ara1208-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1208-grafico-check.svg
	./bin/ara1208 demo > /dev/null
	./bin/ara1208 automate exemplo/messages.json > /dev/null

clean:
	rm -rf target node_modules __pycache__ tools/__pycache__ bin/.ara1208-bin
	find . -name __pycache__ -type d -prune -exec rm -rf {} + 2>/dev/null || true
