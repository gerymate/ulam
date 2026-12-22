// Command readme regenerates the CLI examples from the repository root.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
)

const (
	begin = "<!-- BEGIN generated examples -->"
	end   = "<!-- END generated examples -->"
)

func main() {
	write := flag.Bool("write", false, "update README.md instead of printing it")
	flag.Parse()

	data, err := os.ReadFile("README.md")
	if err != nil {
		log.Fatal(err)
	}
	doc := string(data)
	if strings.Count(doc, begin) != 1 || strings.Count(doc, end) != 1 {
		log.Fatal("README.md must contain exactly one pair of example markers")
	}
	before, rest, _ := strings.Cut(doc, begin)
	_, after, ok := strings.Cut(rest, end)
	if !ok {
		log.Fatal("README.md example markers are out of order")
	}

	block := examples()
	if strings.HasPrefix(rest, "\r\n") {
		block = strings.ReplaceAll(block, "\n", "\r\n")
	}
	updated := before + begin + block + end + after
	if *write {
		err = os.WriteFile("README.md", []byte(updated), 0644)
	} else {
		_, err = fmt.Print(updated)
	}
	if err != nil {
		log.Fatal(err)
	}
}

func examples() string {
	// Generate the command labels and output from the same fixed arguments.
	// Never interpret README text as a command.
	commands := [][]string{
		{"-start", "41", "-n", "400", "-hlm", "erase"},
		{"-hlm", "mark", "-m1", "(", "-m2", ")", "-n", "23"},
		{"-hlm", "eraseothers", "-n", "40"},
	}
	escape := strings.NewReplacer("(", `\(`, ")", `\)`)
	var block strings.Builder
	for _, args := range commands {
		cmd := exec.Command("go", append([]string{"run", "ulam.go"}, args...)...)
		cmd.Stderr = os.Stderr
		output, err := cmd.Output()
		if err != nil {
			log.Fatalf("%s: %v", cmd, err)
		}

		fmt.Fprintf(&block, "\n*$ go run ulam.go %s*\n```\n", escape.Replace(strings.Join(args, " ")))
		for line := range strings.SplitSeq(strings.TrimSuffix(string(output), "\n"), "\n") {
			// Leading spaces position the numbers in the spiral.
			fmt.Fprintln(&block, strings.TrimRight(line, " "))
		}
		block.WriteString("```\n")
	}
	return block.String()
}
