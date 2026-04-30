#!/usr/bin/env sh
set -eu
# Read the provider request from stdin. This tiny example ignores it and returns
# a fixed structured result.
cat >/dev/null
printf '%s\n' '{"outputs":{"message":"hello from command provider"},"artifacts":{},"logs":"echo provider invoked"}'
