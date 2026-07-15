#!/bin/bash
for file in $(find ./out/bin -type f); do
    ./out/bin/${file##*/}
    echo ${file##*/} $?
done
