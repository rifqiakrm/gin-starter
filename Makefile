GO_FILES = $(shell go list ./... | grep -v /test/integration/ | grep -v /features/)

MIGRATIONS=./db/migrations

.PHONY: handler
handler:
	@echo "⏳ Generating handler for $(module).$(version).$(entity)"
	@go run ./cmd/modulegen/main.go handler --schema=$(module) --version=$(version) --entity=$(entity)

.PHONY: repository
repository:
	@echo "⏳ Generating repository for $(module).$(version).$(entity)"
	@go run ./cmd/modulegen/main.go repository --schema=$(module) --version=$(version) --entity=$(entity)

.PHONY: service
service:
	@echo "⏳ Generating service for $(module).$(version).$(entity)"
	@go run ./cmd/modulegen/main.go service --schema=$(module) --version=$(version) --entity=$(entity)

.PHONY: module-all
module-all:
	@$(MAKE) handler module=$(module) version=$(version) entity=$(entity)
	@$(MAKE) repository module=$(module) version=$(version) entity=$(entity)
	@$(MAKE) service module=$(module) version=$(version) entity=$(entity)


.PHONY: resource
resource:
	go run ./cmd/entitygen \
		--table=$(table) \
		--schema=$(module) \
		--migrations=$(MIGRATIONS) \
		--mode=resource

.PHONY: entity
entity:
	go run ./cmd/entitygen \
		--table=$(table) \
		--schema=$(module) \
		--migrations=$(MIGRATIONS) \
		--out=./modules/$(module)/entity
		--mode=entity

.PHONY: key.generate
key.generate:
	bin/generate-key.sh

.PHONY: format
format:
	bin/format.sh

.PHONY: check.import
check.import:
	bin/check-import.sh

.PHONY: cleanlintcache
cleanlintcache:
	golangci-lint cache clean

.PHONY: lint
lint: cleanlintcache
	golangci-lint run ./...

.PHONY: pretty	
pretty: tidy format lint

.PHONY: cleantestcache
cleantestcache:
	go clean -testcache

.PHONY: test.unit
test.unit: cleantestcache
	go test -v -race $(GO_FILES)

.PHONY: mockgen
mockgen:
	bin/generate-mock.sh

.PHONY: dep-download
dep-download:
	go mod download

.PHONY: tidy
tidy:
	go mod tidy

.PHONY: vendor
vendor:
	go mod vendor

.PHONY: cover
cover: cleantestcache
	go test -v -race $(GO_FILES) -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html
	go tool cover -func coverage.out 

.PHONY: coverhtml
coverhtml: cleantestcache
	go test -v -race $(GO_FILES) -coverprofile=coverage.out
	go tool cover -html=coverage.out

.PHONY: compile-server
compile-server:
	CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -ldflags '-extldflags "-static"' -o deploy/gin-backend-server main.go

.PHONY: docker-build-server
docker-build-server:
	docker build --no-cache -t gin-backend-server:latest -f Dockerfile .

.PHONY: test.integration
test.integration:
	bin/godog.sh

TEMP_DIR := /tmp/migrations_$(module)

.PHONY: all-db-migrate
all-db-migrate:
	bin/migrate.sh $(url)

# Create migrations in subfolders for readability
.PHONY: migration-table
migration-table:
	migrate create -ext sql -dir db/migrations/$(module)/tables $(name)

# Create migrations in subfolders for readability
.PHONY: migration-mongo-table
migration-mongo-table:
	migrate create -ext js -dir db/migrations/$(module)/mongo_tables $(name)

.PHONY: migration-view
migration-view:
	migrate create -ext sql -dir db/migrations/$(module)/views $(name)

# Internal helper: flatten tables + views into one temp folder
prepare-migrations:
	rm -rf $(TEMP_DIR)
	mkdir -p $(TEMP_DIR)
	cp db/migrations/$(module)/*/*.sql $(TEMP_DIR) || true

# Run migrations with flattened structure
.PHONY: migrate
migrate: prepare-migrations
	migrate -path $(TEMP_DIR) -database "$(url)?sslmode=disable&search_path=$(module)" -verbose up
	rm -rf $(TEMP_DIR)

.PHONY: rollback
rollback: prepare-migrations
	migrate -path $(TEMP_DIR) -database "$(url)?sslmode=disable&search_path=$(module)" -verbose down 1
	rm -rf $(TEMP_DIR)

.PHONY: rollback-all
rollback-all: prepare-migrations
	migrate -path $(TEMP_DIR) -database "$(url)?sslmode=disable&search_path=$(module)" -verbose down -all
	rm -rf $(TEMP_DIR)

.PHONY: force-migrate
force-migrate: prepare-migrations
	migrate -path $(TEMP_DIR) -database "$(url)?sslmode=disable&search_path=$(module)" -verbose force $(version)
	rm -rf $(TEMP_DIR)

# Schema migrations stay flat (no tables/views separation)
.PHONY: schema
schema:
	migrate create -ext sql -dir db/schemas $(name)

.PHONY: migrate-schema
migrate-schema:
	migrate -path db/schemas -database "$(url)?sslmode=disable" -verbose up

.PHONY: rollback-schema
rollback-schema:
	migrate -path db/schemas -database "$(url)?sslmode=disable" -verbose down 1

.PHONY: force-schema
force-schema:
	migrate -path db/schemas -database "$(url)?sslmode=disable" -verbose force $(version)

.PHONY: rollback-schema-all
rollback-schema-all:
	migrate -path db/schemas -database "$(url)?sslmode=disable" -verbose down -all

.PHONY: validate-migration
validate-migration:
	bin/validate-migration.sh

.PHONY: seed
seed:
	go run db/seeders/main.go
