.PHONY: install models doctor check
install:
	sh scripts/bootstrap-linux.sh
models:
	sh scripts/setup-models.sh
doctor:
	sh scripts/doctor.sh
check:
	sh -n scripts/bootstrap-linux.sh scripts/setup-models.sh scripts/doctor.sh
