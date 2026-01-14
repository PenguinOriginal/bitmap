#!/bin/bash

# Ensure the script stops if any command fails
set -e

# Helper function to verify output file existence
verify_output() {
    local file=$1
    if [ -f "$file" ]; then
        echo "[PASS] $file exists."
    else
        echo "[FAIL] $file does not exist!"
        exit 1
    fi
}

# Test cases
echo "Running default and additional test cases for bitmap editor..."

# Default test cases
./bitmap
verify_output "sample.bmp"

./bitmap apply --filter=blue sample.bmp sample-filtered-blue.bmp
verify_output "sample-filtered-blue.bmp"

./bitmap apply --filter=red sample.bmp sample-filtered-red.bmp
verify_output "sample-filtered-red.bmp"

./bitmap apply --filter=green sample.bmp sample-filtered-green.bmp
verify_output "sample-filtered-green.bmp"

./bitmap apply --filter=negative sample.bmp sample-filtered-negative.bmp
verify_output "sample-filtered-negative.bmp"

./bitmap apply --filter=pixelate sample.bmp sample-filtered-pixelate.bmp
verify_output "sample-filtered-pixelate.bmp"

./bitmap apply --filter=blur sample.bmp sample-filtered-blur.bmp
verify_output "sample-filtered-blur.bmp"

./bitmap apply --rotate=right --rotate=right sample.bmp sample-rotated-right-right.bmp
verify_output "sample-rotated-right-right.bmp"

./bitmap header sample.bmp | grep "Pixels"

./bitmap apply --crop=20-20-100-100 sample.bmp sample-cropped-20-20-80-80.bmp
verify_output "sample-cropped-20-20-80-80.bmp"

./bitmap apply --crop=400-300 sample.bmp sample-cropped-400-300.bmp
verify_output "sample-cropped-400-300.bmp"

./bitmap apply --mirror=horizontal --rotate=right --filter=negative --rotate=left --filter=green sample.bmp sample-mh-rr-fn-rl-fg.bmp
verify_output "sample-mh-rr-fn-rl-fg.bmp"

# Additional test cases
./bitmap apply --filter=blue --filter=negative sample.bmp sample-filtered-blue-negative.bmp
verify_output "sample-filtered-blue-negative.bmp"

./bitmap apply --mirror=horizontal sample.bmp sample-mirrored-horizontal.bmp
verify_output "sample-mirrored-horizontal.bmp"

./bitmap apply --mirror=vertical sample.bmp sample-mirrored-vertical.bmp
verify_output "sample-mirrored-vertical.bmp"

./bitmap apply --rotate=right --rotate=right sample.bmp sample-rotated-180.bmp
verify_output "sample-rotated-180.bmp"

./bitmap apply --crop=50-50-200-200 --filter=red sample.bmp sample-cropped-red.bmp
verify_output "sample-cropped-red.bmp"

# Invalid cases
if ./bitmap apply --filter=invalid_filter sample.bmp output-invalid-filter.bmp 2>/dev/null; then
    echo "[FAIL] Invalid filter did not fail as expected."
    exit 1
else
    echo "[PASS] Invalid filter case handled correctly."
fi

if ./bitmap apply --rotate=diagonal sample.bmp output-invalid-rotate.bmp 2>/dev/null; then
    echo "[FAIL] Invalid rotate did not fail as expected."
    exit 1
else
    echo "[PASS] Invalid rotate case handled correctly."
fi

echo "All test cases completed successfully."
