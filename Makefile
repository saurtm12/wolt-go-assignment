export GOBIN	  ?= $(shell go env GOPATH)/bin

GO_RUN_ENTRYPOINT := go run
OAPI_CODEGEN      := github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen
oapi-gen/%:		OAPI_DIR = ${*}/api
oapi-gen/%:		## Generate server code with oapi-codegen for single service
	@echo Generating server for ${@F}
	mkdir -p ${OAPI_DIR}
	${GO_RUN_ENTRYPOINT} ${OAPI_CODEGEN} -generate spec -package api ./${*}/openapi.yaml > ${OAPI_DIR}/spec.go
	${GO_RUN_ENTRYPOINT} ${OAPI_CODEGEN} -generate types -package api ./${*}/openapi.yaml > ${OAPI_DIR}/models.go
	${GO_RUN_ENTRYPOINT} ${OAPI_CODEGEN} -generate chi-server -package api ./${*}/openapi.yaml > ${OAPI_DIR}/server.go

start-server/%: ## running server 
	@echo Running server ${@F}
	go run ${*}/cmd/main.go

run-test:
	@echo Run test for all
	go test ./... -v