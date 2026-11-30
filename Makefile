image=paskalmaksim/k8s-supervisord:dev
export KUBECONFIG ?= $(HOME)/.kube/dev

run:
	go run ./cmd/main.go -config=config.yaml -graceful-shutdown=0 -verbose

test:
	go mod tidy
	go fmt ./cmd/... ./pkg/... ./internal/...
	go vet ./cmd/... ./pkg/... ./internal/...
	go test --race -coverprofile coverage.out ./cmd/... ./pkg/...
	go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest run -v

build:
	docker build --pull --push --platform=linux/amd64,linux/arm64 -t $(image) .

deploy:
	kubectl apply -f ./example/test-deployment.yaml

clean:
	kubectl delete -f ./example/test-deployment.yaml

release:
	go run github.com/goreleaser/goreleaser/v2@latest release --clean --skip=validate --snapshot