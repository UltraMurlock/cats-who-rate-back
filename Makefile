.PHONY: password-hash open-api

password-hash:
	$(if $(PASSWORD),,$(error PASSWORD is empty. Usage: make hashpassword PASSWORD=<password>))
	go run ./cmd/hashpassword "$(PASSWORD)"

open-api:
	swag init -g ./cmd/app/main.go -o docs --outputTypes yaml --parseInternal