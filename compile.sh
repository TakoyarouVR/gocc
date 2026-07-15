#!/bin/bash
for file in $(find ./asm/ -type f -name "*.s"); do
    f=`basename ${file} .s`
    gcc ./out/asm/${f}.s -o ./out/bin/${f}
    chmod +x ./out/${f}
done
