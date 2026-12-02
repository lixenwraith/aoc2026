ARGS := $(filter-out run,$(MAKECMDGOALS))
DAY := $(word 1,$(ARGS))
PART := $(word 2,$(ARGS))
FLAGS := $(strip $(if $(DAY),-day $(DAY)) $(if $(PART),-part $(PART)))

.PHONY: run $(ARGS)

run:
	go run cmd/main.go$(if $(FLAGS), $(FLAGS))

ifneq ($(ARGS),)
$(DAY): run
	@:

NOOP_TARGETS := $(sort $(filter-out $(DAY),$(ARGS)))
ifneq ($(NOOP_TARGETS),)
$(NOOP_TARGETS):
	@:
endif
endif
