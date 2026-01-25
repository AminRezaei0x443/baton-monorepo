#!/bin/bash

# Build the new binary and capture output
build_output=$(go build -o=lab/rly-new 2>&1)
build_status=$?

if [ $build_status -eq 0 ]; then
    mv -f lab/rly-new lab/rly
    echo "Build successful! Replaced old 'rly' with new version."
else
    echo "Build failed. Errors:"
    echo "$build_output"  # Print Go's error output
    rm -f lab/rly-new
    exit 1
fi