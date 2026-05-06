package classpath

import (
	"encoding/xml"
	"io"
	"os"
)

type Entry struct {
	Kind string `xml:"kind,attr"`
	Path string `xml:"path,attr"`
}

type classpath struct {
	Entries []Entry `xml:"classpathentry"`
}

func GetEntries(classpathFile string) (entries []Entry, err error) {
	fp, err := os.Open(classpathFile)
	if err != nil {
		return nil, err
	}
	defer fp.Close()

	// xml 파일 읽기
	data, err := io.ReadAll(fp)
	if err != nil {
		return nil, err
	}

	var root classpath
	err = xml.Unmarshal(data, &root)
	if err != nil {
		return nil, err
	}

	return root.Entries, nil
}
