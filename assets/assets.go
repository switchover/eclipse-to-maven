package assets

import _ "embed"

//go:embed pom.xml
var pomXml []byte

func Read() []byte {
	return pomXml
}
