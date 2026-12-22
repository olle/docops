package docops

import (
	"sort"
	"strings"
)

type Contact struct {
	Name  string
	URL   string
	Email string
}

type License struct {
	Name string
	URL  string
}

type Info struct {
	Title          string
	Name           string
	Namespace      string
	Description    string
	Version        string
	TermsOfService string
	Contact        *Contact
	License        *License
}

type ServerVariable struct {
	Default     string
	Description string
	Enum        []string
}

type Server struct {
	URL         string
	Description string
	Variables   map[string]ServerVariable
}

type ExternalDocumentation struct {
	Description string
	URL         string
}

type Tag struct {
	Name         string
	Description  string
	ExternalDocs *ExternalDocumentation
}

type Schema struct {
	Type                 string
	Format               string
	Ref                  string
	Title                string
	Description          string
	Default              any
	Example              any
	Enum                 []any
	Required             []string
	Properties           map[string]*Schema
	Items                *Schema
	AdditionalProperties *Schema
	Nullable             bool
}

type Parameter struct {
	Name        string
	In          string
	Description string
	Required    bool
	Deprecated  bool
	Schema      *Schema
	Example     any
}

type MediaType struct {
	Schema  *Schema
	Example any
}

type RequestBody struct {
	Description string
	Required    bool
	Content     map[string]MediaType
}

type Response struct {
	Code        string
	Description string
	Content     map[string]MediaType
}

type Operation struct {
	ID           string
	Summary      string
	Description  string
	Tags         []string
	Deprecated   bool
	ExternalDocs *ExternalDocumentation
	Parameters   []Parameter
	RequestBody  *RequestBody
	Responses    map[string]Response
}

type PathItem struct {
	Path        string
	Summary     string
	Description string
	Parameters  []Parameter
	Get         *Operation
	Put         *Operation
	Post        *Operation
	Delete      *Operation
	Options     *Operation
	Head        *Operation
	Patch       *Operation
	Trace       *Operation
}

type Message struct {
	Name        string
	Title       string
	Summary     string
	Description string
	ContentType string
	Payload     *Schema
	Headers     *Schema
	Traits      []MessageTrait
}

type MessageTrait struct {
	Name        string
	Title       string
	Summary     string
	Description string
	Headers     *Schema
}

type Channel struct {
	Name        string
	Description string
	Parameters  []Parameter
	Publish     *Operation
	Subscribe   *Operation
	Messages    map[string]Message
}

type Field struct {
	Name        string
	Type        string
	Description string
	Default     any
}

type Components struct {
	Schemas    map[string]*Schema
	Parameters map[string]Parameter
	Responses  map[string]Response
	Messages   map[string]Message
}

type StandardDocument struct {
	Source      string
	Kind        Kind
	SpecVersion string
	ID          string
	Info        Info
	Servers     []Server
	Tags        []Tag
	Paths       []PathItem
	Channels    []Channel
	Operations  map[string]Operation
	Components  Components
	Schema      *Schema
	Fields      []Field
	Structure   Structure
	C4          *C4Model
	Extensions  map[string]any
}

func SpecificationFromStandard(doc StandardDocument) Specification {
	var channels, operations, paths, properties, fields []string
	methods := methodsFromPaths(doc.Paths)
	for _, channel := range doc.Channels {
		channels = appendUnique(channels, channel.Name)
	}
	for name := range doc.Operations {
		operations = appendUnique(operations, name)
	}
	for _, path := range doc.Paths {
		paths = appendUnique(paths, path.Path)
	}
	if doc.Schema != nil {
		for name := range doc.Schema.Properties {
			properties = appendUnique(properties, name)
		}
	}
	for _, field := range doc.Fields {
		fields = appendUnique(fields, field.Name)
	}

	id := doc.ID
	if doc.Kind == AvroKind {
		id = PreferredTitle(id, qualifiedAvroName(doc.Info.Namespace, doc.Info.Name))
	}
	structure := Structure{
		Channels:      SortedCopy(channels),
		Operations:    SortedCopy(operations),
		Paths:         SortedCopy(paths),
		Methods:       methods,
		Properties:    SortedCopy(properties),
		Fields:        SortedCopy(fields),
		Elements:      SortedCopy(doc.Structure.Elements),
		Relationships: append([]string(nil), doc.Structure.Relationships...),
	}
	if len(structure.Elements) == 0 {
		structure.Elements = SortedCopy(doc.Structure.Elements)
	}
	if len(structure.Relationships) == 0 {
		structure.Relationships = append([]string(nil), doc.Structure.Relationships...)
	}
	return Specification{
		Source:      doc.Source,
		Kind:        doc.Kind,
		SpecVersion: doc.SpecVersion,
		ID:          id,
		Version:     doc.Info.Version,
		Title:       PreferredTitle(doc.Info.Title, doc.Info.Name),
		Name:        doc.Info.Name,
		Description: doc.Info.Description,
		Structure:   structure,
		C4:          doc.C4,
	}
}

func methodsFromPaths(paths []PathItem) []Method {
	var methods []Method
	for _, path := range paths {
		for name, operation := range map[string]*Operation{
			"get":     path.Get,
			"put":     path.Put,
			"post":    path.Post,
			"delete":  path.Delete,
			"options": path.Options,
			"head":    path.Head,
			"patch":   path.Patch,
			"trace":   path.Trace,
		} {
			if operation == nil {
				continue
			}
			methods = append(methods, Method{
				Name:        strings.ToUpper(name),
				Path:        path.Path,
				OperationID: operation.ID,
				Summary:     operation.Summary,
			})
		}
	}
	sort.Slice(methods, func(i, j int) bool {
		if methods[i].Name != methods[j].Name {
			return methods[i].Name < methods[j].Name
		}
		if methods[i].Path != methods[j].Path {
			return methods[i].Path < methods[j].Path
		}
		return methods[i].OperationID < methods[j].OperationID
	})
	return methods
}
