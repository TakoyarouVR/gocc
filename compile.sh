#!/bin/bash
for file in $(find ./asm/ -type f -name "*.s"); do
    f=`basename ${file} .s`
    gcc ./asm/${f}.s -o out/${f}
    chmod +x ./out/${f}
done
