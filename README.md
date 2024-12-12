bitmap
Learning Objectives

    Bits and bytes
    I/O
    Algorithms
    Files

Abstract

In this project, you will create a tool called bitmap to:

    Read and write bitmap image files.
    Apply basic image processing algorithms.
    Manipulate and transform bitmap images.
    
help function

$ ./bitmap
Usage:
  bitmap <command> [arguments]

The commands are:
  header    prints bitmap file header information
  apply     applies processing to the image and saves it to the file
$ ./bitmap header --helps
Usage:
  bitmap header <source_file>

Description:
  Prints bitmap file header information
$ ./bitmap apply --help
Usage:
  bitmap apply [options] <source_file> <output_file>

The options are:
  -h, --help      prints program usage information
  ...