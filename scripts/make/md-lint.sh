#!/bin/sh

# This comment is used to simplify checking local copies of the script.  Bump
# this number every time a significant change is made to this script.
#
# AdGuard-Project-Version: 4

verbose="${VERBOSE:-0}"
readonly verbose

# Don't use -f, because we use globs in this script.
set -e -o 'pipefail' -u

if [ "$verbose" -gt '0' ]; then
	set -x
fi

# Check the new Smart DHCP docs alongside upstream Markdown files.
markdownlint \
	./*.md \
	./docs/MISSION.md \
	./docs/CONTEXT.md \
	./docs/RESOURCES.md \
	./docs/adr/0001-keep-smart-dhcp-out-of-the-data-plane.md \
	./docs/smart-dhcp-requirements.md \
	./docs/smart-dhcp-technical-design.md \
	./internal/next/changelog.md \
	./internal/dhcpd/*.md \
	./internal/dhcpsvc/*.md \
	./openapi/*.md \
	./scripts/*.md \
	;
