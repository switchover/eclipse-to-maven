package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"eclipse-to-maven/classpath"
	"eclipse-to-maven/pom"
)

const Version = "v0.2"

func main() {
	classpathFile, groupId, artifactId, output, createJar, ok := getCommandArgs()
	if !ok {
		os.Exit(1)
	}

	if !fileExists(classpathFile) {
		fmt.Printf("Classpath file '%s' does not exist\n", classpathFile)
		return
	}

	entries, err := classpath.GetEntries(classpathFile)
	if err != nil {
		fmt.Printf("Error reading classpath file '%s': %s\n", classpathFile, err)
		return
	}

	libEntries := make([]classpath.Entry, 0)
	for _, entry := range entries {
		if entry.Kind == "lib" {
			libEntries = append(libEntries, entry)
		}
	}

	projectDir := filepath.Dir(classpathFile)

	xml, err := pom.GetUpdatedPomXml(projectDir, groupId, artifactId, libEntries, createJar)
	if err != nil {
		fmt.Printf("Error generating updated pom.xml: %s\n", err)
		return
	}

	if fileExists(output) {
		fmt.Printf("Output file '%s' already exists. Skipping generation.\n", output)
		return
	}

	err = os.WriteFile(output, []byte(xml), 0644)
	if err != nil {
		fmt.Printf("Error writing output file: %s\n", err)
	} else {
		fmt.Printf("Updated pom.xml generated successfully at '%s'\n", output)
	}

}

func getCommandArgs() (classpath, groupId, artifactId, output string, createJar, ok bool) {
	ver := flag.Bool("version", false, "Print version")

	flag.StringVar(&classpath, "classpath", "", "Path to the Eclipse .classpath file")
	flag.StringVar(&groupId, "groupId", "", "Maven artifact's groupId")
	flag.StringVar(&artifactId, "artifactId", "", "Maven artifact's artifactId")
	flag.StringVar(&output, "output", "pom.xml", "Output file path for the generated pom.xml (default: pom.xml)")
	flag.BoolVar(&createJar, "createJar", false, "Create a jar file for each directory in the classpath (default: false)")

	flag.Usage = func() {
		flagSet := flag.CommandLine
		_, _ = fmt.Fprintf(os.Stderr, "\nUsage of %s [options]\n", os.Args[0])
		order := []string{"classpath", "groupId", "artifactId", "output", "version"}
		for _, name := range order {
			flag := flagSet.Lookup(name)
			if flag != nil {
				_, _ = fmt.Fprintf(os.Stderr, "  --%-10s\t%s\n", flag.Name, flag.Usage)
			}
		}
	}

	flag.Parse()

	if *ver {
		fmt.Println("Eclipse to Maven Tool version :", Version)
		os.Exit(0)
	}

	if classpath == "" {
		fmt.Println("There is no 'classpath' argument.")
		flag.Usage()
		return
	}

	if groupId == "" || artifactId == "" {
		fmt.Println("There is no 'groupId' or 'artifactId' argument.")
		flag.Usage()
		return
	}

	ok = true
	return
}

func fileExists(file string) bool {
	info, err := os.Stat(file)
	if os.IsNotExist(err) {
		return false
	}
	return !info.IsDir()
}
