build: main.wasm wasm_exec.js xray.schema.json xray.schema.cn.json
	mkdir -p ../public
	mv main.wasm wasm_exec.js xray.schema.json xray.schema.cn.json ../public/
.PHONY: build

dev-lite:
	wget -nc https://mmmray.github.io/xray-online/main.wasm
	wget -nc https://mmmray.github.io/xray-online/wasm_exec.js
	wget -nc https://mmmray.github.io/xray-online/xray.schema.json
.PHONY: build-lite

assets/xray-patched: xray-version.txt
	rm -rf assets/xray-core assets/xray-patched
	mkdir -p assets
	cd assets && \
		git clone https://github.com/xtls/xray-core && \
		cd xray-core && \
		git checkout -f $$(cat ../../xray-version.txt)
	cat xray-wasm.patch | (cd assets/xray-core && git apply)
	mv assets/xray-core assets/xray-patched

assets/geoip.dat:
	mkdir -p assets
	cd assets && wget https://github.com/zuckerhalo/geotrim/releases/latest/download/geoip.dat

assets/geosite.dat:
	mkdir -p assets
	cd assets && wget https://github.com/zuckerhalo/geotrim/releases/latest/download/geosite.dat

wasm_exec.js: go.mod Makefile
	install -m 644 "$$(go env GOROOT)/lib/wasm/wasm_exec.js" $@

# Prefer native Binaryen. The npm build is slower but works without a system install.
WASM_OPT ?= $(shell command -v wasm-opt || echo 'npx --yes --package=binaryen@125.0.0 wasm-opt')

main.wasm: assets/geoip.dat assets/geosite.dat assets/xray-patched main.go go.mod go.sum xray-wasm.patch overlay.go Makefile
	go run overlay.go > assets/overlay.json
	GOARCH=wasm GOOS=js go build -overlay=assets/overlay.json -trimpath -ldflags="-s -w -buildid=" -o assets/main.wasm main.go
	BINARYEN_CORES=2 $(WASM_OPT) -Oz --enable-bulk-memory --enable-nontrapping-float-to-int --enable-sign-ext \
		--strip-debug --strip-producers assets/main.wasm -o $@

.PHONY: test-wasm
test-wasm: main.wasm wasm_exec.js
	node test-wasm.mjs

assets/Xray-docs-next-main:
	mkdir -p assets
	cd assets && curl -fL https://github.com/XTLS/Xray-docs-next/archive/refs/heads/main.tar.gz | tar xvzf -

xray.schema.json: assets/Xray-docs-next-main
	find assets/Xray-docs-next-main/docs/ru/config/ -type f | sort | xargs grep -HI '' \
		| cut -d: -f2- \
		| PYTHONUNBUFFERED=1 \
		python3 scrape-docs.py "Основные модули конфигурации" \
		> xray.schema.json


xray.schema.cn.json:
	find assets/Xray-docs-next-main/docs/config/ -type f | sort | xargs grep -HI '' \
		| cut -d: -f2- \
		| PYTHONUNBUFFERED=1 \
		python3 scrape-docs.py "基础配置模块" \
		> xray.schema.cn.json