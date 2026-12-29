export GOWORK := off
export GOTOOLCHAIN := go1.27.5
export PYTHONDONTWRITEBYTECODE := 1
.PHONY: check tools memefish l0 l1 l2 l3 compare

check:
	$(MAKE) tools
	$(MAKE) l0
	$(MAKE) l1
	$(MAKE) l2

tools:
	bash scripts/tools.sh

memefish:
	MEMEFISH_VERSION=v0.9.0 go -C probes/memefish test -mod=readonly -count=1 -v .
	MEMEFISH_VERSION=v0.9.1-0.20261214042842-474ec071d986 go -C probes/memefish test -mod=readonly -modfile=main.mod -count=1 -v .

l0: memefish
	python3 -m unittest discover -s scripts -v
	python3 scripts/generate.py
	go -C probes/zetajones test -mod=readonly -count=1 -v .

l1:
	python3 scripts/generate.py verify
	test "$$(go list -mod=readonly -m -f '{{.Version}}' cloud.google.com/go/spanner)" = v1.96.1
	test "$$(go -C legacy list -mod=readonly -m -f '{{.Version}}' cloud.google.com/go/spanner)" = v1.76.1
	test "$$(go list -mod=readonly -m -f '{{.Version}}' github.com/googleapis/go-sql-spanner)" = v1.28.0
	go mod tidy -diff
	go -C legacy mod tidy -diff
	go -C probes/memefish mod tidy -diff
	go -C probes/memefish mod tidy -modfile=main.mod -diff
	go -C probes/zetajones mod tidy -diff
	go test -mod=readonly -count=1 -short -v ./...
	go -C legacy test -mod=readonly -count=1 -short ./...

l2:
	python3 scripts/generate.py verify
	bash scripts/emulator.sh

l3:
	python3 scripts/generate.py verify
	bash scripts/runtime.sh omni-lts
	bash scripts/runtime.sh omni-r6

compare:
	$(MAKE) l2
	$(MAKE) l3
	python3 scripts/runtime_report.py
