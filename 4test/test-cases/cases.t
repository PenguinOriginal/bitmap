
default test - case:

./bitmap

./bitmap apply --filter=blue sample.bmp sample-filtered-blue.bmp

./bitmap apply --filter=red sample.bmp sample-filtered-red.bmp

./bitmap apply --filter=green sample.bmp sample-filtered-green.bmp

./bitmap apply --filter=negative sample.bmp sample-filtered-negative.bmp

./bitmap apply --filter=pixelate sample.bmp sample-filtered-pixelate.bmp

./bitmap apply --filter=blur sample.bmp sample-filtered-blur.bmp

./bitmap apply --rotate=right --rotate=right sample.bmp sample-rotated-right-right.bmp

./bitmap header sample.bmp | grep "Pixels"

./bitmap apply --crop=20-20-100-100 sample.bmp sample-cropped-20-20-80-80.bmp

./bitmap apply --crop=400-300 sample.bmp sample-cropped-400-300.bmp

./bitmap apply --mirror=horizontal --rotate=right --filter=negative --rotate=left --filter=green sample.bmp sample-mh-rr-fn-rl-fg.bmp



not default test - case:

./bitmap apply --filter=pixelate sample.bmp .bmp

./bitmap apply header --filter=pixelate --filter=green --rotate=right --mirror=vertical sample.bmp applyANDheader.bmp

./bitmap appply --filter=pixelate --filter=green --rotate=right --mirror=vertical sample.bmp extra_commands.bmp --filter=red --filter=green

./bitmap apply --filter=pixelate sample.bmp --filter=red --filter=green not_correct_arguments.bmp


