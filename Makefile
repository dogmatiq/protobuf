# The TypeScript sources live alongside the .proto files in each package
# directory, rather than in "src".
JS_SOURCE_FILES += $(shell PATH="$(PATH)" git-find . -path '*/*' -name '*.ts' -not -name '*.test.ts')

-include .makefiles/Makefile
-include .makefiles/pkg/protobuf/v2/Makefile
-include .makefiles/pkg/protobuf/v2/with-primo.mk
-include .makefiles/pkg/go/v1/Makefile
-include .makefiles/pkg/js/v1/Makefile
-include .makefiles/pkg/js/v1/with-pnpm.mk
-include .makefiles/pkg/js/v1/with-tsc.mk
-include .makefiles/pkg/js/v1/with-arethetypeswrong.mk
-include .makefiles/pkg/js/v1/with-publint.mk
-include .makefiles/pkg/vscode/v1/Makefile
-include .makefiles/pkg/changelog/v2/Makefile
-include .makefiles/pkg/apm/v1/Makefile

# PROTO_BREAKING_RULES is the comma-separated list of Buf breaking-change rule
# categories that the .proto files are checked against. FILE is the strictest
# category; it also protects the generated Go and TypeScript APIs, which the
# wire-only categories do not.
PROTO_BREAKING_RULES ?= FILE

# PROTO_BREAKING_BRANCH is the branch whose .proto files the working tree must
# remain compatible with. For a pull request, it is the branch that the PR is
# merged into.
PROTO_BREAKING_BRANCH ?= $(or $(GITHUB_BASE_REF),main)

# PROTO_BREAKING_RELEASE_LINE is the major version line whose latest stable
# release the working tree must remain compatible with. Until v1.0.0 is tagged,
# only PROTO_BREAKING_BRANCH is checked.
PROTO_BREAKING_RELEASE_LINE ?= v1

.PHONY: ci
ci:: protobuf-breaking

# protobuf-breaking --- Fails if the .proto files are not backward compatible
# with the target branch and the latest stable release.
.PHONY: protobuf-breaking
protobuf-breaking: $(MF_TOOL_REQ)
	internal/bin/check-protobuf-breaking \
		"$$(jq -r '."makefiles.dev".protobuf.importPath' package.json)" \
		"$(PROTO_BREAKING_RULES)" \
		"$(PROTO_BREAKING_BRANCH)" \
		"$(PROTO_BREAKING_RELEASE_LINE)"

.makefiles/%:
	@curl -sfL https://makefiles.dev/v1 | bash /dev/stdin "$@"
