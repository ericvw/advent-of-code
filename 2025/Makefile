GO ?= go

srcs := $(wildcard day*/main.go)
puzzles := $(patsubst day%/main.go,puzzle_%,$(srcs))
answers := $(puzzles:puzzle_%=answer_%.txt)

include $(CURDIR)/../mk-common/common.mk

answer_%.txt: puzzle_% input_%.txt
	./$< < $(filter-out $<, $^) | tee $@

.NOTINTERMEDIATE: puzzle_%
puzzle_%: day%/main.go
	$(GO) build -o $@ ./day$*

.PHONY: lint
lint: lint-code

.PHONY: lint-code
lint-code:
	golangci-lint run ./...

.PHONY: format
format:
	golangci-lint fmt ./...

distclean:
	$(RM) $(puzzles)
