SHELL := /bin/bash

VERSION	= 0.10.0

TERRAFORM	  = terraform
TERRAFORM_VERSION = "~> 1.11"

GO	 = go
MODULE	 = $(shell env GO111MODULE=on $(GO) list -m)
PKGS	 = $(shell env GO111MODULE=on $(GO) list ./... | grep -v /vendor/)
TESTPKGS = $(shell env GO111MODULE=on $(GO) list -f \
		'{{ if or .TestGoFiles .XTestGoFiles }}{{ .ImportPath }}{{ end }}' \
		$(PKGS))
TESTPKGS_MSSQL = $(filter %/mssql,$(TESTPKGS))
TESTPKGS_OTHER = $(filter-out %/mssql,$(TESTPKGS))

ifeq ($(OS),Windows_NT)
	OPERATING_SYSTEM=Windows
else
	UNAME_S := $(shell uname -s)
	ifeq ($(UNAME_S),Linux)
		OPERATING_SYSTEM=Linux
	endif
	ifeq ($(UNAME_S),Darwin)
		OPERATING_SYSTEM=MacOS
	endif
endif

INSTALL_PATH=~/.terraform.d/plugins/terraform.local/$(shell basename $(shell dirname $(MODULE)))/$(shell basename $(MODULE) | cut -d'-' -f3)/${VERSION}/$(shell $(GO) env GOOS)_$(shell $(GO) env GOARCH)

default: install

build:
	CGO_ENABLED=0 $(GO) build -o $(shell basename $(MODULE))

release:
	# Runs goreleaser locally (testrun)
	goreleaser release --rm-dist --skip-sign --skip-publish

install: build
	mkdir -p $(INSTALL_PATH)
	mv $(shell basename $(MODULE)) $(INSTALL_PATH)/

test:
	echo $(TESTPKGS) | xargs -t -n4 $(GO) test $(TESTARGS) -timeout=30s -parallel=4

testacc: testacc-mssql testacc-other

testacc-mssql:
	if [ -f .local.env ]; then source .local.env; fi && TF_ACC=1 TERRAFORM_VERSION=$(TERRAFORM_VERSION) $(GO) test $(TESTPKGS_MSSQL) -v $(TESTARGS) -timeout 120m

testacc-other:
	if [ -f .local.env ]; then source .local.env; fi && TF_ACC=1 TERRAFORM_VERSION=$(TERRAFORM_VERSION) $(GO) test $(TESTPKGS_OTHER) -v $(TESTARGS) -timeout 120m

testacc-local: testacc-local-mssql testacc-local-other

testacc-local-mssql:
	if [ -f .local.env ]; then source .local.env; fi && TF_ACC_LOCAL=1 TERRAFORM_VERSION=$(TERRAFORM_VERSION) $(GO) test $(TESTPKGS_MSSQL) -v $(TESTARGS) -timeout 120m

testacc-local-other:
	if [ -f .local.env ]; then source .local.env; fi && TF_ACC_LOCAL=1 TERRAFORM_VERSION=$(TERRAFORM_VERSION) $(GO) test $(TESTPKGS_OTHER) -v $(TESTARGS) -timeout 120m

docker-start:
	cd test-fixtures/local && export TERRAFORM_VERSION=$(TERRAFORM_VERSION) && ${TERRAFORM} init && ${TERRAFORM} apply -auto-approve -var="operating_system=${OPERATING_SYSTEM}"

docker-stop:
	cd test-fixtures/local && TERRAFORM_VERSION=$(TERRAFORM_VERSION) ${TERRAFORM} destroy -auto-approve -var="operating_system=${OPERATING_SYSTEM}"

azure-create:
	cd test-fixtures/all && export TERRAFORM_VERSION=$(TERRAFORM_VERSION) && ${TERRAFORM} init && ${TERRAFORM} apply -auto-approve

azure-destroy:
	cd test-fixtures/all && TERRAFORM_VERSION=$(TERRAFORM_VERSION) ${TERRAFORM} destroy -auto-approve

-include local.mk
