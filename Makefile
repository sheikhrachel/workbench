.PHONY: default compose shutdown

default: compose

compose:
ifndef fast
	docker compose build --no-cache
endif
	docker compose up

shutdown:
	docker compose down
