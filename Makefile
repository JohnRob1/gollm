.PHONY: install models doctor check test
install:
	sh scripts/bootstrap-linux.sh
models:
	sh scripts/setup-models.sh
doctor:
	sh scripts/doctor.sh
check:
	sh -n scripts/bootstrap-linux.sh scripts/setup-models.sh scripts/doctor.sh
test:
	go test -race ./...
	go vet ./...
