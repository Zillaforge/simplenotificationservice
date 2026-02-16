OWNER ?= ociscloud
PROJECT ?= SimpleNotificationService
ABBR ?= sns
IMAGE_NAME ?= simple-notification-service
WORK_PATH ?= /home/simplenotificationservice
ARCH ?= $(shell uname -m | sed 's/x86_64/amd64/' | sed 's/aarch64/arm64/')
GOVERSION ?= 1.22.4
PREVERSION ?= 0.4.2
VERSION ?= $(shell cat VERSION)
LOCAL_PWD := $(shell pwd)
HOST_PWD := $(or $(HOST_PROJECT_PATH),$(LOCAL_PWD))
GO_PROXY ?= "https://proxy.golang.org,http://proxy.pegasus-cloud.com:8078"
OS?=ubuntu

# Release Mode could be dev or prod,
# dev: default, will add commit id to version
# prod: will use version only
RELEASE_MODE ?= dev
COMMIT_ID ?= $(shell git rev-parse --short=8 HEAD)

sed = sed
ifeq ("$(shell uname -s)", "Darwin")	# BSD sed, like MacOS
	sed += -i ''
else	# GNU sed, like LinuxOS
	sed += -i''
endif

ifeq ($(RELEASE_MODE), prod)
    RELEASE_VERSION := $(VERSION)
else
    RELEASE_VERSION := $(VERSION)-$(COMMIT_ID)
endif

.PHONY: go-build
go-build:
	@echo "Build Binary"
	@go build -ldflags="-s -w" -o tmp/$(PROJECT)_$(RELEASE_VERSION)

.PHONY: build
build: go-build
ifeq ($(OS), ubuntu)
	@sh build/build-debian.sh
else
	@sh build/build-rpm.sh
endif

.PHONY: set-version
set-version:
	@echo "Set Version $(RELEASE_VERSION)"
	@$(sed) -e'/$(PREVERSION)/{s//$(RELEASE_VERSION)/;:b' -e'n;bb' -e\}  $(LOCAL_PWD)/build/SimpleNotificationService.spec
	@$(sed) -e'/$(PREVERSION)/{s//$(RELEASE_VERSION)/;:b' -e'n;bb' -e\}  $(LOCAL_PWD)/constants/common.go
	@$(sed) -e'/$(PREVERSION)/{s//$(RELEASE_VERSION)/;:b' -e'n;bb' -e\}  $(LOCAL_PWD)/main.go
	@$(sed) -e'/$(PREVERSION)/{s//$(RELEASE_VERSION)/;:b' -e'n;bb' -e\}  $(LOCAL_PWD)/etc/simple-notification-service-server.yaml
	@$(sed) -e'/$(PREVERSION)/{s//$(RELEASE_VERSION)/;:b' -e'n;bb' -e\}  $(LOCAL_PWD)/etc/simple-notification-service-consumer.yaml
	@$(sed) -e'/$(PREVERSION)/{s//$(RELEASE_VERSION)/;:b' -e'n;bb' -e\}  $(LOCAL_PWD)/Makefile

.PHONY: release
release: 
	@make set-version
	@mkdir -p tmp
	@rm -rf tmp/$(OS)
	@docker run --name build-env -e GOPROXY=$(GO_PROXY) -e GOSUMDB="off" --network=host -v $(HOST_PWD):$(WORK_PATH) -w $(WORK_PATH) $(OWNER)/golang:$(GOVERSION)-$(OS)-$(ARCH) make OS=$(OS) build
	@docker rm -f build-env
	@mkdir tmp/$(OS)
	@mv tmp/$(PROJECT)* tmp/$(OS)

.PHONY: release-image
release-image: 
	@make set-version
	@rm -rf build/scratch_image/tmp
	@rm -rf tmp/container
	@docker run --rm --name build-env -e GOPROXY=$(GO_PROXY) -e GOSUMDB="off" --network=host -v $(HOST_PWD):/home $(OWNER)/golang:$(GOVERSION)-$(OS)-$(ARCH) make build-container
	@mkdir -p tmp/container
	@docker build -t ociscloud/$(IMAGE_NAME):$(RELEASE_VERSION) build/scratch_image/ --no-cache

.PHONY: push-image
push-image:
	@echo "Check Image ociscloud/$(IMAGE_NAME):$(RELEASE_VERSION)"
	@docker image inspect ociscloud/$(IMAGE_NAME):$(RELEASE_VERSION) --format="image existed"
	@echo "Push Image"
	@docker logout
	@docker login -u ociscloud --password-stdin <<< "DOCKER HUB KEY"
	@docker image push ociscloud/$(IMAGE_NAME):$(RELEASE_VERSION)
	@docker logout

.PHONY: start-server
start-server:
	@go run main.go -c docker-compose/etc/sns-server.yaml server serve
# 	@go run main.go -c etc/simple-notification-service-server.yaml server serve

.PHONY: start-consumer
start-consumer:
	@go run main.go -c etc/simple-notification-service-consumer.yaml consumer serve

.PHONY: start-dev-env
start-dev-env:
	@make start-dev-persistent
	@make start-dev-system
	@make start-dev-service
	
.PHONY: start-dev-service
start-dev-service: docker-compose/service/docker-compose.*.yaml
	@for f in $^; do ARCH=$(ARCH) PWD=$(HOST_PWD) COMPOSE_IGNORE_ORPHANS=True docker-compose -f $${f} -p "pegasus-service" up -d --no-recreate || true ; done

.PHONY: start-dev-system
start-dev-system: docker-compose/system/docker-compose.*.yaml
	@for f in $^; do COMPOSE_IGNORE_ORPHANS=True docker-compose -f $${f} -p "pegasus-system" up -d --no-recreate || true ; done

.PHONY: start-dev-persistent
start-dev-persistent: docker-compose/persistent/docker-compose.*.yaml
	@for f in $^; do COMPOSE_IGNORE_ORPHANS=True docker-compose -f $${f} -p "pegasus-system" up -d --no-recreate --no-start || true ; done

.PHONY: stop-dev-env # Stop and Remove current service only
stop-dev-env:
	COMPOSE_IGNORE_ORPHANS=True docker-compose -f docker-compose/service/docker-compose.${ABBR}.yaml -p "pegasus-service" down
	
.PHONY: stop-dev-all # Stop and Remove all dependency
stop-dev-all:
	@make stop-dev-service
	@make stop-dev-system

.PHONY: purge-dev-all # Stop and Remove all dependency include persistent network and volume
purge-dev-all:
	@make stop-dev-all
	@make clean-dev-persistent

.PHONY: stop-dev-service
stop-dev-service: docker-compose/service/docker-compose.*.yaml
	@for f in $^; do COMPOSE_IGNORE_ORPHANS=True docker-compose -f $${f} -p "pegasus-service" down -v; done

.PHONY: stop-dev-system
stop-dev-system: docker-compose/system/docker-compose.*.yaml
	@for f in $^; do COMPOSE_IGNORE_ORPHANS=True docker-compose -f $${f} -p "pegasus-system" down -v; done

.PHONY: clean-dev-persistent
clean-dev-persistent: docker-compose/persistent/docker-compose.*.yaml
	@for f in $^; do COMPOSE_IGNORE_ORPHANS=True docker-compose -f $${f} -p "pegasus-system" down -v; done

.PHONY: build-container
build-container:
	@go build -o build/scratch_image/tmp/$(PROJECT)
	@sh build/scratch_image/build_scratch_img_env.sh

.PHONY: generate-swagger
generate-swagger:
	@swagger generate spec -m -o ./swagger.yaml
