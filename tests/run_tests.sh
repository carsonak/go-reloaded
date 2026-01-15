#!/bin/env bash

PROGRAM=${1:?"USAGE: ${0} <program_to_test> [directory_with_test_data]"}
TESTS_DIR=${2:-"."}

bold_red='\033[1;31m'
bold_green='\033[1;32m'
reset='\033[0m'

for dir in "$TESTS_DIR"/test*/
do $PROGRAM "$dir/input" "$dir/output"
    if diff -uq "$dir/output" "$dir/expected" > /dev/null
    then echo -e "${bold_green}OK$reset"
    else echo -e "${bold_red}FAIL$reset"
        diff -u --color "$dir/output" "$dir/expected"
    fi
done
