package docops

import "strings"

type C4Person struct {
	ID          string
	Name        string
	Description string
}

type C4Container struct {
	ID          string
	Name        string
	Technology  string
	Description string
}

type C4System struct {
	ID          string
	Name        string
	Description string
	Containers  []C4Container
}

type C4Relationship struct {
	From        string
	To          string
	Description string
	Technology  string
}

type C4Document struct {
	Version       string
	ID            string
	Title         string
	Description   string
	People        []C4Person
	Systems       []C4System
	Relationships []C4Relationship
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
	}
	for _, item := range arrayValue(object["people"]) {
		obj := objectValue(item)
		if obj == nil {
			continue
		}
		person := C4Person{ID: StringValue(obj["id"]), Name: StringValue(obj["name"]), Description: StringValue(obj["description"])}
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
		system := C4System{ID: StringValue(obj["id"]), Name: StringValue(obj["name"]), Description: StringValue(obj["description"])}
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
		}
		if rel.From == "" && rel.To == "" && rel.Description == "" {
			continue
		}
		doc.Relationships = append(doc.Relationships, rel)
	}
	return doc, true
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
