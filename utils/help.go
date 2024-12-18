package logics

import (
	"fmt"
	"os"
)

func Help() {
	fmt.Println("Usage:")
	fmt.Println("	bitmap <command> [arguments]\n")
	fmt.Println("The commands are:")
	fmt.Println("$ ./bitmap header --helps")
	fmt.Println("Usage:")
	fmt.Println("    bitmap header <source_file>\n")
	fmt.Println("Description:")
	fmt.Println("    Prints bitmap file header information")
	fmt.Println("$./bitmap apply --help")
	fmt.Println("Usage:")
	fmt.Println("    bitmap apply [options] <source_file> <output_file>\n")
	fmt.Println("The options are:")
	fmt.Println("    -h, --help      prints program usage information")
	fmt.Println("    ...")
	os.Exit(0)
}
