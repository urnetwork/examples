// The packages tool keeps what this repository says about the SDK's packages
// true. The table ../packages.json lists every package: its manager, name and
// version, whether it is live (published), and the proof that the published
// package is ours. This tool writes the table's state into the guides and
// project files and checks the result:
//
//	go run . write            write the pins and the install sections
//	go run . check -offline   check the files against the table
//	go run . check            also ask the public registries
//
// To publish a guide, publish the package first. Then set "live" to true, add
// the proof to the table, run write and check, and commit the result.
//
// The proof is the checksum of each published file, taken from our own build
// and not from the registry. The registries are read without credentials.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: packages write | check [-offline]")
	}
	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	root := flags.String("root", "..", "the examples checkout")
	offline := flags.Bool("offline", false, "don't ask the registries")
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	table, err := readTable(filepath.Join(*root, "packages.json"))
	if err != nil {
		return err
	}
	switch args[0] {
	case "write":
		paths, err := writeFiles(*root, table)
		for _, path := range paths {
			fmt.Println("wrote", path)
		}
		return err
	case "check":
		problems, err := checkFiles(*root, table)
		if err != nil {
			return err
		}
		if !*offline {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
			defer cancel()
			answers := publicRegistries().check(ctx, table)
			for _, answer := range answers {
				fmt.Println(answer)
				if answer.failed {
					problems = append(problems, answer.String())
				}
			}
		}
		for _, problem := range problems {
			fmt.Fprintln(os.Stderr, "problem:", problem)
		}
		if 0 < len(problems) {
			return fmt.Errorf("%d problems", len(problems))
		}
		fmt.Println("ok")
		return nil
	}
	return fmt.Errorf("unknown command %q", args[0])
}
