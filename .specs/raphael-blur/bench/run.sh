#!/bin/sh
# Reproduces the measurements of .specs/raphael-blur.md.
# Needs Go >= 1.25, gcc with OpenMP, and an x86-64 CPU with AVX2 and FMA.
# The Go program writes the input and bild's output to /tmp, which the C program reads.
set -eu
cd "$(dirname "$0")"
go mod tidy
go build -o /tmp/blurbench .
gcc -O3 -fopenmp -mavx2 -mfma -fno-tree-vectorize -fno-tree-slp-vectorize -o /tmp/blur_novec c/blur.c -lm
gcc -O3 -fopenmp -march=native -ffast-math -o /tmp/blur_vec c/blur.c -lm
for case in "1000 10" "1000 250" "2000 250"; do
	set -- $case
	echo "== ${1}x${1}, radius $2"
	/tmp/blurbench "$1" "$2"
	/tmp/blur_novec "$1" "$2" 0 # scalar, no auto-vectorisation
	/tmp/blur_vec "$1" "$2" 1   # explicit AVX2/FMA
done
