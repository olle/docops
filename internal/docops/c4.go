package docops

import "strings"

type DocOpsLink struct {
	Rel    string
	Target string
	Title  string
	Node   string
}

type C4Metadata struct {
	Properties map[string]string
	Tags       []string
	URL        string
	Links      []DocOpsLink
}

type C4Person struct {
	ID          string
	Name        string
	Description string
	Metadata    C4Metadata
}

type C4Container struct {
	ID          string
	Name        string
	Technology  string
	Description string
	Metadata    C4Metadata
}

type C4System struct {
	ID          string
	Name        string
	Description string
	Containers  []C4Container
	Metadata    C4Metadata
}

type C4Relationship struct {
	From        string
	To          string
	Description string
	Technology  string
	Metadata    C4Metadata
}

type C4View struct {
	Key         string
	Kind        string
	Scope       string
	Title       string
	Description string
}

type C4Element struct {
	ID          string
	Name        string
	Description string
	Technology  string
	Kind        string
	ParentID    string
	Properties  map[string]string
	Tags        []string
	URL         string
	Links       []DocOpsLink
}

type C4Relation struct {
	From        string
	To          string
	Description string
	Technology  string
	Properties  map[string]string
	Tags        []string
	URL         string
	Links       []DocOpsLink
}

type C4Model struct {
	Elements      []C4Element
	Relationships []C4Relation
	Views         []C4View
}

type C4Document struct {
	Version       string
	ID            string
	Title         string
	Description   string
	Metadata      C4Metadata
	People        []C4Person
	Systems       []C4System
	Relationships []C4Relationship
	Views         []C4View
}

type C4Parser interface {
	Parse(object map[string]any) (C4Document, bool)
}

type DocOpsC4Parser struct{}

func (DocOpsC4Parser) Parse(object map[string]any) (C4Document, bool) {
	marker := StringValue(object["docops"])
	if !isC4MarkerValue(marker) {
		return C4Document{}, false
	}
	doc := C4Document{
		Version:     c4Version(marker),
		ID:          PreferredTitle(StringValue(object["id"]), extensionString(object, "id")),
		Title:       StringValue(object["title"]),
		Description: StringValue(object["description"]),
		Metadata:    c4Metadata(object),
	}
	for _, item := range arrayValue(object["people"]) {
		obj := objectValue(item)
		if obj == nil {
			continue
		}
		person := C4Person{
			ID:          StringValue(obj["id"]),
			Name:        StringValue(obj["name"]),
			Description: StringValue(obj["description"]),
			Metadata:    c4Metadata(obj),
		}
		if person.ID == "" && person.Name == "" {
			continue
		}
		doc.People = append(doc.People, person)
	}
	for _, item := range arrayValue(object["systems"]) {
		obj := objectValue(item)
		if obj == nil {
			continue
		}
		system := C4System{
			ID:          StringValue(obj["id"]),
			Name:        StringValue(obj["name"]),
			Description: StringValue(obj["description"]),
			Metadata:    c4Metadata(obj),
		}
		for _, c := range arrayValue(obj["containers"]) {
			cobj := objectValue(c)
			if cobj == nil {
				continue
			}
			container := C4Container{
				ID:          StringValue(cobj["id"]),
				Name:        StringValue(cobj["name"]),
				Technology:  StringValue(cobj["technology"]),
				Description: StringValue(cobj["description"]),
				Metadata:    c4Metadata(cobj),
			}
			if container.ID == "" && container.Name == "" {
				continue
			}
			system.Containers = append(system.Containers, container)
		}
		if system.ID == "" && system.Name == "" && len(system.Containers) == 0 {
			continue
		}
		doc.Systems = append(doc.Systems, system)
	}
	for _, item := range arrayValue(object["relationships"]) {
		obj := objectValue(item)
		if obj == nil {
			continue
		}
		rel := C4Relationship{
			From:        StringValue(obj["from"]),
			To:          StringValue(obj["to"]),
			Description: StringValue(obj["description"]),
			Technology:  StringValue(obj["technology"]),
			Metadata:    c4Metadata(obj),
		}
		if rel.From == "" && rel.To == "" && rel.Description == "" {
			continue
		}
		doc.Relationships = append(doc.Relationships, rel)
	}
	for _, item := range arrayValue(object["views"]) {
		obj := objectValue(item)
		if obj == nil {
			continue
		}
		view := C4View{
			Key:         StringValue(obj["key"]),
			Kind:        StringValue(obj["kind"]),
			Scope:       StringValue(obj["scope"]),
			Title:       StringValue(obj["title"]),
			Description: StringValue(obj["description"]),
		}
		if view.Key == "" && view.Kind == "" {
			continue
		}
		doc.Views = append(doc.Views, view)
	}
	return doc, true
}

func c4Metadata(object map[string]any) C4Metadata {
	meta := C4Metadata{
		Properties: map[string]string{},
	}
	for key, value := range objectValue(object["properties"]) {
		meta.Properties[key] = StringValue(value)
	}
	switch tags := object["tags"].(type) {
	case []string:
		meta.Tags = append([]string(nil), tags...)
	case []any:
		for _, tag := range tags {
			if text := StringValue(tag); text != "" {
				meta.Tags = append(meta.Tags, text)
			}
		}
	case string:
		meta.Tags = splitDSLTags([]string{tags})
	}
	ext := objectValue(object["x-docops"])
	if ext != nil {
		if url := StringValue(ext["url"]); url != "" {
			meta.URL = url
		}
		for _, item := range arrayValue(ext["links"]) {
			link := objectValue(item)
			if link == nil {
				continue
			}
			entry := DocOpsLink{
				Rel:    StringValue(link["rel"]),
				Target: StringValue(link["target"]),
				Title:  StringValue(link["title"]),
				Node:   StringValue(link["node"]),
			}
			if entry.Target != "" {
				meta.Links = append(meta.Links, entry)
			}
		}
		for key, value := range objectValue(ext["properties"]) {
			meta.Properties[key] = StringValue(value)
		}
		if len(meta.Tags) == 0 {
			switch tags := ext["tags"].(type) {
			case []any:
				for _, tag := range tags {
					if text := StringValue(tag); text != "" {
						meta.Tags = append(meta.Tags, text)
					}
				}
			case string:
				meta.Tags = splitDSLTags([]string{tags})
			}
		}
	}
	if url := StringValue(object["url"]); meta.URL == "" && url != "" {
		meta.URL = url
	}
	if len(meta.Properties) == 0 {
		meta.Properties = nil
	}
	return meta
}

func c4Version(marker string) string {
	marker = strings.TrimSpace(marker)
	if strings.HasPrefix(marker, "c4/") {
		return strings.TrimPrefix(marker, "c4/")
	}
	return marker
}

func extensionString(object map[string]any, key string) string {
	ext := objectValue(object["x-docops"])
	if ext == nil {
		return ""
	}
	return StringValue(ext[key])
}

func (d C4Document) Structure() Structure {
	var elements []string
	var relationships []string
	for _, person := range d.People {
		elements = appendUnique(elements, "person:"+preferredC4Name(person.Name, person.ID))
	}
	for _, system := range d.Systems {
		elements = appendUnique(elements, "system:"+preferredC4Name(system.Name, system.ID))
		for _, container := range system.Containers {
			label := "container:" + preferredC4Name(container.Name, container.ID)
			if container.Technology != "" {
				label += " [" + container.Technology + "]"
			}
			elements = appendUnique(elements, label)
		}
	}
	for _, rel := range d.Relationships {
		label := preferredC4Name(rel.From, "?") + " -> " + preferredC4Name(rel.To, "?")
		if rel.Description != "" {
			label += ": " + rel.Description
		}
		if rel.Technology != "" {
			label += " (" + rel.Technology + ")"
		}
		relationships = append(relationships, label)
	}
	return Structure{Elements: SortedCopy(elements), Relationships: relationships}
}

func preferredC4Name(values ...string) string {
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" {
			return value
		}
	}
	return ""
}
