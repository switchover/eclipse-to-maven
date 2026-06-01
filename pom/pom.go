package pom

import (
	"fmt"
	"os"
	"os/exec"
	"path"
	"strings"

	"eclipse-to-maven/assets"
	"eclipse-to-maven/classpath"

	"github.com/beevik/etree"
)

func GetUpdatedPomXml(projectDir, groupId, artifactId string, entries []classpath.Entry, createJar bool) (pom string, err error) {
	bytes := assets.Read()

	doc := etree.NewDocument()
	if err = doc.ReadFromBytes(bytes); err != nil {
		return
	}

	groupIdElement := doc.FindElement("project/groupId")
	if groupIdElement != nil {
		groupIdElement.SetText(groupId)
	} else {
		return "", fmt.Errorf("groupId element not found in pom.xml")
	}

	artifactIdElement := doc.FindElement("project/artifactId")
	if artifactIdElement != nil {
		artifactIdElement.SetText(artifactId)
	} else {
		return "", fmt.Errorf("artifactId element not found in pom.xml")
	}

	nameElement := doc.FindElement("project/name")
	if nameElement != nil {
		nameElement.SetText(artifactId)
	} else {
		return "", fmt.Errorf("name element not found in pom.xml")
	}

	dependenciesElement := doc.FindElement("project/dependencies")
	if dependenciesElement == nil {
		return "", fmt.Errorf("dependencies element not found in pom.xml")
	}

	for _, entry := range entries {
		resolvedPath := entry.Path
		if filePath, ok := shouldCreateJar(projectDir, entry.Path); ok {
			if !createJar {
				return "", fmt.Errorf("dependency '%s' is not a jar file", filePath)
			}
			resolvedPath, err = createJarFromDirectory(filePath)
			if err != nil {
				return "", err
			}
		}

		normalizedPath := strings.ReplaceAll(resolvedPath, "\\", "/")
		filename := strings.TrimSuffix(path.Base(normalizedPath), ".jar")

		systemPath := "${project.basedir}/" + resolvedPath
		if isRootedPath(resolvedPath) {
			systemPath = resolvedPath
		}

		dependencyElement := etree.NewElement("dependency")
		dependencyElement.CreateElement("groupId").SetText(groupId + ".3rdparty")
		dependencyElement.CreateElement("artifactId").SetText(filename)
		dependencyElement.CreateElement("version").SetText("0.0.0")
		dependencyElement.CreateElement("scope").SetText("system")
		dependencyElement.CreateElement("systemPath").SetText(systemPath)

		dependenciesElement.AddChild(dependencyElement)
	}

	settings := &etree.IndentSettings{
		Spaces:  4,
		UseCRLF: true,
	}
	doc.IndentWithSettings(settings)
	pom, err = doc.WriteToString()

	return
}

func isRootedPath(p string) bool {
	if p == "" {
		return false
	}

	if strings.HasPrefix(p, "/") || strings.HasPrefix(p, "\\") {
		return true
	}

	if len(p) >= 3 {
		c := p[0]
		isDriveLetter := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
		if isDriveLetter && p[1] == ':' && (p[2] == '\\' || p[2] == '/') {
			return true
		}
	}

	return false
}

func shouldCreateJar(projectDir, entryPath string) (string, bool) {
	if strings.HasSuffix(strings.ToLower(entryPath), ".jar") {
		return "", false
	}

	if !isRootedPath(entryPath) {
		entryPath = path.Join(projectDir, entryPath)
	}

	info, err := os.Stat(entryPath)
	if err != nil {
		return "", false
	}

	return strings.ReplaceAll(entryPath, "\\", "/"), info.IsDir()
}

func createJarFromDirectory(dirPath string) (string, error) {
	normalizedPath := strings.TrimRight(strings.ReplaceAll(dirPath, "\\", "/"), "/")
	dirName := path.Base(normalizedPath)
	if dirName == "" || dirName == "." || dirName == "/" {
		return "", fmt.Errorf("invalid directory path for jar creation: %s", dirPath)
	}

	parentDir := path.Dir(normalizedPath)
	jarPath := parentDir + "/" + dirName + ".jar"

	cmd := exec.Command("jar", "-cvf", jarPath, dirPath)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("failed to create jar from directory '%s': %w (%s)", dirPath, err, strings.TrimSpace(string(output)))
	}

	return jarPath, nil
}
