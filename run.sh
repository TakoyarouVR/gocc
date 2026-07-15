#!/bin/bash
for file in $(find ./out/ -type f); do
    ./out/${file##*/}
    echo ${file##*/} $?
done
