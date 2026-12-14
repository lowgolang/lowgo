#!/bin/sh
set -e

export REPOROOT="$(dirname $(realpath ${0}))"
cd ${REPOROOT}

FAILED=0

info () {
	echo "\033[38;2;31;31;223mINFO:\033[0m $*"
}

check () {
    if [ "$1" = "" ]; then
        echo "\033[38;2;223;31;31mFAIL:\033[0m ${2} is not installed!"
        exit 1
    fi
    info "${2} found at ${1}."
}

if [ "$GO" = "" ]; then
    GO="$(which go)"
fi
check "$GO" Go

if [ "$BASH" = "" ]; then
    BASH="$(which bash)"
fi
check "$BASH" Bash

export GOROOT_BOOTSTRAP="$(${GO} env GOROOT)"

cd src
${BASH} make.bash
