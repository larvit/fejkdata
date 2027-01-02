ARG GO_VERSION=1.27.5
ARG LOWEST_GO_VERSION=1.22.12
# The Go module's tests run in several stages on each Go, so a pull request's CI gives each its own runner.
FROM golang:${GO_VERSION} AS latest-source
ENV GOCACHE=/cache/build GOMODCACHE=/cache/mod
WORKDIR /app
COPY . .
# -race runs every test under the race detector, as the pull request that cuts a release must. The stages based on
# this one run all their tests without it otherwise; latest-race runs with it the ones internal/racepick picks.
ARG RACE

# The root package's tests run alone, so they can have more memory than each of four packages at once. Before the split
# into two stages, on four CPUs and with the race detector, they took 286s at a GOMEMLIMIT of 1GiB and 167s at 2GiB,
# with peaks of 5.9GB and 6.3GB. 3GiB and 6GiB weren't faster, and peaked higher.
# One stage runs the tests ROOT_TESTS matches and the other skips them, so no test is left out. Run without the race
# detector, the matched ones took 76s in sum and the others 88s.
FROM latest-source AS latest-root-source
ENV GOMEMLIMIT=2GiB ROOT_TESTS=^Test[A-Q]

FROM latest-root-source AS latest-root-first
RUN --mount=type=cache,target=/cache \
	go test $RACE -tags racepick -run "$ROOT_TESTS" . && touch /tested

FROM latest-root-source AS latest-root-rest
RUN --mount=type=cache,target=/cache \
	go test $RACE -tags racepick -skip "$ROOT_TESTS" . && touch /tested

FROM latest-source AS latest-data
RUN --mount=type=cache,target=/cache \
	GOMEMLIMIT=1GiB go test $RACE -tags racepick -p 4 ./data/... && touch /tested

FROM latest-source AS latest-packages
# gofmt runs here only: its output is the toolchain's, and the lowest Go's gofmt formats some code differently.
# Valid while the lowest supported Go is not the latest.
RUN unformatted="$(gofmt -l .)"; test -z "$unformatted" || \
	{ echo "unformatted files:"; echo "$unformatted"; exit 1; }
RUN --mount=type=cache,target=/cache \
	go vet -tags dbload ./... && \
	go run github.com/fzipp/gocyclo/cmd/gocyclo@v0.6.0 -over 7 -ignore _test . && \
	root="$(go list -m)" && packages="$(go list ./...)" && \
	others="$(echo "$packages" | grep -vxF "$root" | grep -vE "^$root/data(/|\$)")" && \
	GOMEMLIMIT=1GiB go test $RACE -tags racepick -p 4 $others && touch /tested

FROM latest-source AS latest-race
RUN --mount=type=cache,target=/cache \
	GOMEMLIMIT=2GiB go run ./internal/racepick/run && touch /tested

# The coverage run counts across packages, since the root package's tests reach most of the engine. It is a
# run of its own: with the race detector on as well, package data/sv_SE's tests take longer than go test's timeout of
# ten minutes.
FROM latest-source AS covered
RUN --mount=type=cache,target=/cache \
	go test -coverpkg=./... -coverprofile=/coverage.out ./...

FROM scratch AS coverage
COPY --from=covered /coverage.out /

FROM golang:${LOWEST_GO_VERSION} AS lowest-source
ENV GOCACHE=/cache/build GOMODCACHE=/cache/mod
WORKDIR /app
COPY . .
RUN lowest="go$(sed -n 's/^go \([0-9]*\.[0-9]*\).*/\1/p' go.mod)" && \
	{ test "$(go env GOVERSION | cut -d. -f1-2)" = "$lowest" || \
		{ echo "LOWEST_GO_VERSION is not $lowest, go.mod's go line"; exit 1; }; }

FROM lowest-source AS lowest-root
RUN --mount=type=cache,target=/cache \
	go test . && touch /tested

FROM lowest-source AS lowest-packages
RUN --mount=type=cache,target=/cache \
	go vet -tags dbload ./... && \
	root="$(go list -m)" && packages="$(go list ./...)" && \
	others="$(echo "$packages" | grep -vxF "$root")" && go test $others && touch /tested

FROM golang:${GO_VERSION} AS vulnerabilities
WORKDIR /app
COPY . .
RUN go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 -scan module -format json > /report.json

FROM scratch AS vulnerability-report
COPY --from=vulnerabilities /report.json /

# The full image ships git, which patch_release's tests drive.
FROM python:3.15.3 AS release-tooling
COPY release-tooling/ /release-tooling/
COPY .github/workflows/ /.github/workflows/
COPY renovate.json /renovate.json
COPY Dockerfile /Dockerfile
COPY compose.yaml /compose.yaml
RUN python3 -m unittest discover -s /release-tooling -p '*_test.py' && touch /tested

FROM python:3.15.3-slim AS data-import
COPY data-import/ /data-import/
COPY data/ /data/
RUN python3 -m unittest discover -s /data-import -p '*_test.py' && touch /tested

FROM golang:${GO_VERSION} AS cli
ENV GOCACHE=/cache/build GOMODCACHE=/cache/mod
WORKDIR /app
COPY . .
RUN --mount=type=cache,target=/cache \
	CGO_ENABLED=0 go build -o /fejkdata ./cmd/fejkdata
RUN test "$(echo '{/misc.territory[SE].alpha2}' | /fejkdata --seed 1 --today 2026-01-15)" = SE && touch /tested

FROM python:3.15.3-slim AS python-package
COPY README.md /README.md
COPY python-package/ /python-package/
COPY testdata/shell_advice.json /testdata/shell_advice.json
COPY --from=cli /fejkdata /python-package/fejkdata/bin/fejkdata
RUN cd /python-package && python3 -m unittest discover -p '*_test.py' && touch /tested

FROM golang:${GO_VERSION} AS npm-wasm
ENV GOCACHE=/cache/build GOMODCACHE=/cache/mod
WORKDIR /app
COPY . .
RUN --mount=type=cache,target=/cache \
	GOOS=js GOARCH=wasm go vet ./npm-package/wasm && \
	mkdir /npm-package && \
	GOOS=js GOARCH=wasm go build -trimpath -ldflags='-s -w' -o /npm-package/fejkdata.wasm ./npm-package/wasm && \
	cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" /npm-package/

FROM scratch AS npm-package-built
COPY npm-package/ /npm-package/
COPY --from=npm-wasm /npm-package/ /npm-package/
COPY LICENSE DATA-LICENSES.md data/en_US/WORDNET-LICENSE.txt /npm-package/

# Each stage that runs the package's tests kills them after ten minutes, since a hung one would otherwise
# hold CI until someone cancels it. They take about a minute.
FROM node:26.15.1-slim AS npm-package
COPY --from=npm-package-built /npm-package/ /npm-package/
COPY README.md /README.md
COPY testdata/is_template.json /testdata/is_template.json
COPY --from=cli /fejkdata /fejkdata
RUN cd /npm-package && FEJKDATA_CLI=/fejkdata timeout -k 10 600 node --test && touch /tested

FROM node:22.3.0-slim AS npm-package-lowest
COPY --from=npm-package-built /npm-package/ /npm-package/
COPY README.md /README.md
COPY testdata/is_template.json /testdata/is_template.json
COPY --from=cli /fejkdata /fejkdata
RUN cd /npm-package && \
	lowest="$(sed -n 's/.*"node": ">=\([0-9.]*\)".*/\1/p' package.json)" && \
	{ test "$(node --version)" = "v$lowest" || \
		{ echo "this stage runs Node $(node --version), but package.json's engines minimum is $lowest"; exit 1; }; } && \
	FEJKDATA_CLI=/fejkdata timeout -k 10 600 node --test && touch /tested

FROM oven/bun:1.5.0 AS npm-package-bun
COPY --from=npm-package-built /npm-package/ /npm-package/
COPY README.md /README.md
COPY testdata/is_template.json /testdata/is_template.json
COPY --from=cli /fejkdata /fejkdata
RUN cd /npm-package && FEJKDATA_CLI=/fejkdata timeout -k 10 600 bun test --timeout 60000 render.test.js && touch /tested

# Deno imports the package over HTTP, as a browser does, and from disk.
FROM denoland/deno:2.9.10 AS npm-package-deno
COPY --from=npm-package-built /npm-package/ /npm-package/
RUN cd /npm-package && timeout -k 10 600 deno test --no-check --no-lock --allow-net --allow-read --allow-import load.deno.js && touch /tested

# Not one of the build's checks: `docker compose run --rm --build npm-mutate` runs it.
FROM npm-package AS npm-package-mutate
# procps holds `ps`, which StrykerJS calls to stop a run that timed out.
RUN apt-get update && apt-get install -y --no-install-recommends procps && rm -rf /var/lib/apt/lists/*
RUN npm install --global --no-fund --no-audit @stryker-mutator/core@10.1.1
COPY --from=npm-package-deno /usr/bin/deno /usr/local/bin/deno
WORKDIR /npm-package
# StrykerJS tests each change in a copy of the package under .stryker-tmp, and the tests read these two from the folder above the package.
RUN mkdir .stryker-tmp && cp -r /README.md /testdata .stryker-tmp/
ENV FEJKDATA_CLI=/fejkdata
CMD ["stryker", "run", "stryker.config.json"]

FROM node:26.15.1-slim AS npm-package-types
RUN npm install --global --no-fund --no-audit typescript@7.1.2
COPY npm-package/package.json npm-package/index.d.ts npm-package/shipped-paths.d.ts /npm-package/
COPY npm-package/typecheck/ /npm-package/typecheck/
RUN cd /npm-package && tsc --project typecheck && touch /tested

FROM python:3.15.3-slim AS python-lint
COPY --from=ghcr.io/astral-sh/ruff:0.17.8-alpine /usr/local/bin/ruff /usr/local/bin/ruff
RUN pip install --no-cache-dir mypy==2.4.1
COPY data-import/ /python/data-import/
COPY release-tooling/ /python/release-tooling/
COPY python-package/ /python/python-package/
RUN ruff check --no-cache /python
# mypy runs inside each folder, since a script imports its siblings by bare name, as `import geo`.
RUN for folder in data-import release-tooling python-package; do (cd /python/$folder && mypy --strict --cache-dir /dev/null .) || exit 1; done && touch /tested

FROM goreleaser/goreleaser:v2.20.7 AS packaging
WORKDIR /check
COPY release-tooling/goreleaser.yaml ./
RUN git init -q && git remote add origin https://github.com/larvit/fejkdata.git && goreleaser check --config goreleaser.yaml && touch /tested

FROM scratch AS tooling
# BuildKit skips a stage nothing copies from.
COPY --from=cli /tested /tmp/cli-tested
COPY --from=release-tooling /tested /tmp/release-tooling-tested
COPY --from=data-import /tested /tmp/data-import-tested
COPY --from=packaging /tested /tmp/packaging-tested
COPY --from=python-lint /tested /tmp/python-lint-tested
COPY --from=python-package /tested /tmp/python-package-tested
COPY --from=npm-package /tested /tmp/npm-package-tested
COPY --from=npm-package-lowest /tested /tmp/npm-package-lowest-tested
COPY --from=npm-package-bun /tested /tmp/npm-package-bun-tested
COPY --from=npm-package-deno /tested /tmp/npm-package-deno-tested
COPY --from=npm-package-types /tested /tmp/npm-package-types-tested

# A pull request's CI builds tooling and each stage copied from below, but not this final stage, so put a check in one
# of those.
FROM tooling
COPY --from=latest-data /tested /tmp/latest-data-tested
COPY --from=latest-packages /tested /tmp/latest-packages-tested
COPY --from=latest-race /tested /tmp/latest-race-tested
COPY --from=latest-root-first /tested /tmp/latest-root-first-tested
COPY --from=latest-root-rest /tested /tmp/latest-root-rest-tested
COPY --from=lowest-packages /tested /tmp/lowest-packages-tested
COPY --from=lowest-root /tested /tmp/lowest-root-tested
