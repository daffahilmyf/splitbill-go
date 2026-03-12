# Makefile

SQLC=sqlc

sqlc:
	$(SQLC) generate

verify-sqlc:
	$(SQLC) generate
	git diff --exit-code
