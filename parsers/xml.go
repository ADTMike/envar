package parsers

import (
	"encoding/xml"
	"fmt"
	"strings"
)

// XMLParser parses XML configuration files. It converts XML elements to a
// nested map structure, with element names as keys and text content as values.
// Attributes are flattened into the element's key namespace.
type XMLParser struct{}

func (p *XMLParser) Name() string     { return "xml" }
func (p *XMLParser) Extensions() []string { return []string{".xml"} }

func (p *XMLParser) Parse(data []byte) (map[string]interface{}, error) {
	var root xmlNode
	if err := xml.Unmarshal(data, &root); err != nil {
		return nil, fmt.Errorf("failed to parse XML: %w", err)
	}
	result := make(map[string]interface{})
	for _, child := range root.Children {
		flattenNode(child, "", result)
	}
	return result, nil
}

type xmlNode struct {
	XMLName  xml.Name
	Attrs    []xml.Attr `xml:",attr"`
	Content  string     `xml:",chardata"`
	Children []xmlNode  `xml:",any"`
}

func flattenNode(node xmlNode, prefix string, result map[string]interface{}) {
	name := strings.ToUpper(node.XMLName.Local)

	for _, attr := range node.Attrs {
		key := name + "_" + strings.ToUpper(attr.Name.Local)
		if prefix != "" {
			key = prefix + "_" + key
		}
		result[key] = attr.Value
	}

	if len(node.Children) == 0 {
		content := strings.TrimSpace(node.Content)
		if content != "" {
			if prefix != "" {
				result[prefix+"_"+name] = content
			} else {
				result[name] = content
			}
		}
	} else {
		childPrefix := name
		if prefix != "" {
			childPrefix = prefix + "_" + name
		}
		for _, child := range node.Children {
			flattenNode(child, childPrefix, result)
		}
	}
}
