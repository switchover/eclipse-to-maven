package pom

import (
	"fmt"
	"strings"

	"eclipse-to-maven/assets"
	"eclipse-to-maven/classpath"

	"github.com/beevik/etree"
)

func GetUpdatedPomXml(groupId, artifactId string, entries []classpath.Entry) (pom string, err error) {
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
		path := entry.Path
		paths := strings.Split(path, "/")
		path = paths[len(paths)-1]
		filename := strings.TrimSuffix(path, ".jar")

		dependencyElement := etree.NewElement("dependency")
		dependencyElement.CreateElement("groupId").SetText(groupId + ".3rdparty")
		dependencyElement.CreateElement("artifactId").SetText(filename)
		dependencyElement.CreateElement("version").SetText("0.0.0")
		dependencyElement.CreateElement("scope").SetText("system")
		dependencyElement.CreateElement("systemPath").SetText("${project.basedir}/" + entry.Path)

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
