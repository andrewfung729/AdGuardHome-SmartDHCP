#!/bin/sh

# This comment is used to simplify checking local copies of the script.  Bump
# this number every time a significant change is made to this script.
#
# AdGuard-Project-Version: 4

verbose="${VERBOSE:-0}"
readonly verbose

# Don't use -f, because we use globs in this script.
set -e -u

if [ "$verbose" -gt '0' ]; then
	set -x
fi

# TODO(e.burkov):  Add README.md and possibly AGHTechDoc.md.
# Keep the list explicit: several large legacy documents are intentionally not
# included in this repository check.
markdownlint \
	./AGENTS.md \
	./docs/MISSION.md \
	./docs/CONTEXT.md \
	./docs/RESOURCES.md \
	./docs/adr/0001-keep-smart-dhcp-out-of-the-data-plane.md \
	./docs/smart-dhcp-requirements.md \
	./docs/smart-dhcp-technical-design.md \
	./CHANGELOG.md \
	./CONTRIBUTING.md \
	./HACKING.md \
	./SECURITY.md \
	./internal/next/changelog.md \
	./internal/dhcpd/*.md \
	./openapi/*.md \
	./scripts/*.md \
	;
