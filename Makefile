include .envrc

# ==================================================================================== #
# HELPERS
# ==================================================================================== #

## help: print this help message
.PHONY: help
help:
	@echo 'Usage:'
	@sed -n 's/^##//p' ${MAKEFILE_LIST} | column -t -s ':' |  sed -e 's/^/ /'

.PHONY: confirm
confirm:
	@echo -n 'Are you sure? [y/N] ' && read ans && [ $${ans:-N} = y ]

# ==================================================================================== #
# DEVELOPMENT
# ==================================================================================== #

## run/api: run the cmd/api application
.PHONY: run/api
run/api:
	go run ./cmd/api -db-dsn=${GREENLIGHT_DB_DSN} 

## db/psql: connect to the database using psql
.PHONY: db/psql
db/psql:
	psql ${GREENLIGHT_DB_DSN}

## db/migrations/new name=$1: create a new database migration
.PHONY: db/migrations/new
db/migrations/new:
	@echo 'Creating migration files for ${name}...'
	migrate create -seq -ext=.sql -dir=./migrations ${name}

## db/migrations/up: apply all up database migrations
.PHONY: db/migrations/up
db/migrations/up: confirm
	@echo 'Running up migrations...'
	migrate -path ./migrations -database ${GREENLIGHT_DB_DSN} up

# ==================================================================================== #
# QUALITY CONTROL
# ==================================================================================== #

## tidy: format all .go files, and tidy and vendor module dependencies
.PHONY: tidy
tidy:
	@echo 'Tidying module dependencies...'
	go mod tidy
	@echo 'Verifying and vendoring module dependencies...'
	go mod verify
	go mod vendor
	@echo 'Formatting .go files...'
	go fmt ./...

## audit: run quality control checks
.PHONY: audit
audit:
	@echo 'Checking module dependencies...'
	go mod tidy -diff
	go mod verify
	@echo 'Vetting code...'
	go vet ./...
	go tool staticcheck ./...
	@echo 'Running tests...'
	go test -race -vet=off ./...

# ==================================================================================== #
# BUILD
# ==================================================================================== #

## build/api: build the cmd/api application
.PHONY: build/api
build/api:
	@echo 'Building cmd/api...'
	go build -ldflags="-s" -o=./bin/api ./cmd/api
	GOOS=linux GOARCH=amd64 go build -ldflags="-s" -o=./bin/linux_amd64/api ./cmd/api

# ==================================================================================== #
# PRODUCTION
# ==================================================================================== #

production_host_ip = "your.ip.address"

## production/connect: connect to the production server
.PHONY: production/connect
production/connect:
	ssh greenlight@${production_host_ip}

## production/deploy/api: deploy the api to production
.PHONY: production/deploy/api
production/deploy/api:
	rsync -P ./bin/linux_amd64/api greenlight@${production_host_ip}:~
	rsync -rP --delete ./migrations greenlight@${production_host_ip}:~
	rsync -P ./remote/production/api.service greenlight@${production_host_ip}:~
	rsync -P ./remote/production/Caddyfile greenlight@${production_host_ip}:~
	ssh -t greenlight@${production_host_ip} '\
		migrate -path ~/migrations -database $$GREENLIGHT_DB_DSN up \
		&& sudo mv ~/api.service /etc/systemd/system/ \
		&& sudo systemctl enable api \
		&& sudo systemctl restart api \
		&& sudo mv ~/Caddyfile /etc/caddy/ \
		&& sudo systemctl reload caddy \
	'

# ==================================================================================== #
# HISTORY REWRITE (SECRET PURGE)
# ==================================================================================== #

## history/help: show guidance for history rewrite options
.PHONY: history/help
history/help:
	@echo 'History rewrite to remove committed secrets (.env, .envrc)'
	@echo 'Options:'
	@echo '  make history/clean           # Use git filter-repo (recommended)'
	@echo '  make history/clean-bfg       # Use BFG Repo-Cleaner (alternative)'
	@echo 'After running, force push: git push --force --tags origin --all'

## history/clean: remove .env and .envrc from entire Git history using git filter-repo
.PHONY: history/clean
history/clean: confirm
	@if ! command -v git-filter-repo >/dev/null 2>&1; then \
		echo 'git-filter-repo not found. Install: pip install git-filter-repo'; \
		exit 1; \
	fi
	@git fetch --all --prune
	@git filter-repo --force --path .env --path .envrc --invert-paths
	@echo 'Done. Now run: git push --force --tags origin --all'

## history/clean-bfg: remove .env and .envrc from entire Git history using BFG
.PHONY: history/clean-bfg
history/clean-bfg: confirm
	@if ! command -v bfg >/dev/null 2>&1; then \
		echo 'BFG not found. Download from https://rtyley.github.io/bfg-repo-cleaner/ and put bfg in PATH'; \
		exit 1; \
	fi
	@git fetch --all --prune
	@bfg --delete-files .env --delete-files .envrc
	@git reflog expire --expire=now --all
	@git gc --prune=now --aggressive
	@echo 'Done. Now run: git push --force --tags origin --all'

## history/verify: quick check that .env/.envrc no longer appear in history
.PHONY: history/verify
history/verify:
	@echo 'Scanning history for .env and .envrc occurrences...'
	@git log --name-only --pretty= | grep -E '^(.env|.envrc)$$' || echo 'No direct path hits found.'
	@echo 'Also consider running: git rev-list --objects --all | grep -E "(.env|.envrc)"'