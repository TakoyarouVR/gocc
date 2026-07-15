#!/bin/bash
for file in $(find ./out/ -type f); do
    ./out/bin/${file##*/}
    echo ${file##*/} $?
done
