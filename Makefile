.PHONY: setup dev test integration-test memory-benchmark memory-exam build android-build

setup:
	go -C backend mod download
	npm --prefix frontend install
	npm --prefix admin install

dev:
	node scripts/dev.mjs

test:
	go test ./backend/...

# 集成测试会写入数据，运行前必须显式指定独立测试数据库。
integration-test:
	@test -n "$$PARTNER_TEST_DATABASE_URL" || (echo 'Set PARTNER_TEST_DATABASE_URL to an isolated PostgreSQL database'; exit 1)
	go test -race ./backend/... -count=1 -timeout=90s

# 本地工程测试只验证流程。memory-exam 使用本地 HTTP 测试服务，不能用其分数评价真实模型。
memory-exam:
	@test -n "$$PARTNER_TEST_DATABASE_URL" || (echo 'Set PARTNER_TEST_DATABASE_URL to an isolated PostgreSQL database with pgvector'; exit 1)
	mkdir -p .build
	PARTNER_TEST_EXAM=1 PARTNER_EXAM_REPORT="$(CURDIR)/.build/memory-exam.json" go test -C backend ./internal/companion -run '^TestExam' -count=1 -v -timeout=6m

memory-benchmark:
	@test -n "$$PARTNER_TEST_DATABASE_URL" || (echo 'Set PARTNER_TEST_DATABASE_URL to an isolated PostgreSQL database with pgvector'; exit 1)
	python3 scripts/memory_benchmark_checks.py
	@mkdir -p .build
	PARTNER_BENCH_REPORT="$(CURDIR)/.build/memory-benchmark.json" go test -C backend -race ./internal/companion -run '^TestMemoryBenchmark' -count=1 -v -timeout=240s
	python3 scripts/memory_benchmark.py .build/memory-benchmark.json --baseline .build/memory-benchmark.top1.json --output .build/memory-comparison.json
	python3 scripts/memory_benchmark.py .build/memory-benchmark.adaptive.json --baseline .build/memory-benchmark.json --output .build/memory-fusion-comparison.json

build:
	CGO_ENABLED=0 go build -buildvcs=false -o .bin/partner ./backend/cmd/partner
	npm --prefix frontend run build
	npm --prefix admin run build

android-build:
	bash scripts/build-native-android.sh
