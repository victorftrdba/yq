#!/bin/bash

testCompletionRuns() {
    result=$(./yq __complete "" 2>&1)
    assertEquals 0 $?
    assertContains "$result" "Completion ended with directive:"
}

testFishCompletesFilesAtRoot() {
    if ! command -v fish >/dev/null; then
        echo "Fish is unavailable; skipping Fish completion test"
        return
    fi

    local binary_dir=$PWD
    local completion_dir
    completion_dir=$(mktemp -d "${SHUNIT_TMPDIR}/completion.XXXXXX") || return 1
    touch "$completion_dir/fish-sample.yml"

    local fish_script='
        yq completion fish | source
        complete -C "$argv[1]"
    '
    local results
    results=$(cd "$completion_dir" && PATH="$binary_dir:$PATH" fish --no-config -c "$fish_script" -- 'yq ')
    assertEquals 0 $?
    assertContains "$results" 'fish-sample.yml'
    assertContains "$results" $'eval\t'

    results=$(cd "$completion_dir" && PATH="$binary_dir:$PATH" fish --no-config -c "$fish_script" -- 'yq ./fish-')
    assertEquals 0 $?
    assertEquals './fish-sample.yml' "$results"

    results=$(cd "$completion_dir" && PATH="$binary_dir:$PATH" fish --no-config -c "$fish_script" -- 'yq -P ')
    assertEquals 0 $?
    assertContains "$results" 'fish-sample.yml'

    results=$(cd "$completion_dir" && PATH="$binary_dir:$PATH" fish --no-config -c "$fish_script" -- 'yq -P ./fish-')
    assertEquals 0 $?
    assertEquals './fish-sample.yml' "$results"

    results=$(cd "$completion_dir" && PATH="$binary_dir:$PATH" fish --no-config -c "$fish_script" -- 'yq -p yaml ./fish-')
    assertEquals 0 $?
    assertEquals './fish-sample.yml' "$results"

    results=$(cd "$completion_dir" && PATH="$binary_dir:$PATH" fish --no-config -c "$fish_script" -- 'yq -p ')
    assertEquals 0 $?
    assertContains "$results" 'yaml'
    assertNotContains "$results" 'fish-sample.yml'

    results=$(cd "$completion_dir" && PATH="$binary_dir:$PATH" fish --no-config -c "$fish_script" -- 'yq completion f')
    assertEquals 0 $?
    assertEquals fish "$results"

    results=$(cd "$completion_dir" && PATH="$binary_dir:$PATH" fish --no-config -c "$fish_script" -- 'yq --out')
    assertEquals 0 $?
    assertContains "$results" $'--output-format\t'
}

source ./scripts/shunit2
