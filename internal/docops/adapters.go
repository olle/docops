package docops

import (
	"sort"
	"strings"
)

type StandardAdapter interface {
	Kind() Kind
	Detect(object map[string]any) bool
	Adapt(path string, object map[string]any) StandardDocument
}

type AdapterRegistry struct {
	adapters []StandardAdapter
}

func NewAdapterRegistry(adapters ...StandardAdapter) AdapterRegistry {
	return AdapterRegistry{adapters: append([]StandardAdapter(nil), adapters...)}
}

func DefaultAdapterRegistry() AdapterRegistry {
	return NewAdapterRegistry(
		C4Adapter{},
		AvroAdapter{},
		JSONSchemaAdapter{},
		OpenAPIAdapter{},
		AsyncAPIAdapter{},
		UnknownAdapter{},
	)
}

func (r AdapterRegistry) Adapt(path string, object map[string]any) StandardDocument {
	for _, adapter := range r.adapters {
		if adapter.Detect(object) {
			return adapter.Adapt(path, object)
		}
	}
	return UnknownAdapter{}.Adapt(path, object)
}

type AvroAdapter struct{}

func (AvroAdapter) Kind() Kind { return AvroKind }

func (AvroAdapter) Detect(object map[string]any) bool {
	return isAvroType(StringValue(object["type"]))
}

func (AvroAdapter) Adapt(path string, object map[string]any) StandardDocument {
	name := StringValue(object["name"])
	namespace := StringValue(object["namespace"])
	return StandardDocument{
		Source: path,
		Kind:   AvroKind,
		ID:     qualifiedAvroName(namespace, name),
		Info: Info{
			Name:        name,
			Namespace:   namespace,
			Description: PreferredTitle(StringValue(object["doc"]), StringValue(object["description"])),
			Version:     StringValue(object["version"]),
		},
		Schema:     schemaFromObject(object),
		Fields:     avroFieldsFromObject(object["fields"]),
		Extensions: extensionsFromObject(object),
	}
}

type JSONSchemaAdapter struct{}

func (JSONSchemaAdapter) Kind() Kind { return JSONSchemaKind }

func (JSONSchemaAdapter) Detect(object map[string]any) bool {
	return StringValue(object["$schema"]) != ""
}

func (JSONSchemaAdapter) Adapt(path string, object map[string]any) StandardDocument {
	return StandardDocument{
		Source:      path,
		Kind:        JSONSchemaKind,
		SpecVersion: schemaDialect(StringValue(object["$schema"])),
		ID:          PreferredTitle(StringValue(object["$id"]), StringValue(object["id"])),
		Info: Info{
			Title:       StringValue(object["title"]),
			Name:        StringValue(object["name"]),
			Description: StringValue(object["description"]),
			Version:     StringValue(object["version"]),
		},
		Schema:     schemaFromObject(object),
		Extensions: extensionsFromObject(object),
	}
}

type OpenAPIAdapter struct{}

func (OpenAPIAdapter) Kind() Kind { return OpenAPIKind }

func (OpenAPIAdapter) Adapt(path string, object map[string]any) StandardDocument {
	info := infoFromObject(object["info"])
	info.Title = PreferredTitle(info.Title, StringValue(object["title"]), StringValue(object["name"]))
	info.Name = PreferredTitle(info.Name, StringValue(object["name"]))
	info.Description = PreferredTitle(info.Description, StringValue(object["description"]))
	info.Version = PreferredTitle(info.Version, StringValue(object["version"]))
	return StandardDocument{
		Source:      path,
		Kind:        OpenAPIKind,
		SpecVersion: StringValue(object["openapi"]),
		ID:          StringValue(object["id"]),
		Info:        info,
		Servers:     serversFromObject(object["servers"]),
		Tags:        tagsFromObject(object["tags"]),
		Paths:       pathItemsFromObject(object["paths"]),
		Components:  componentsFromObject(object["components"]),
		Extensions:  extensionsFromObject(object),
	}
}

func (OpenAPIAdapter) Detect(object map[string]any) bool {
	return StringValue(object["openapi"]) != ""
}

type AsyncAPIAdapter struct{}

func (AsyncAPIAdapter) Kind() Kind { return AsyncAPIKind }

func (AsyncAPIAdapter) Detect(object map[string]any) bool {
	return StringValue(object["asyncapi"]) != ""
}

func (AsyncAPIAdapter) Adapt(path string, object map[string]any) StandardDocument {
	info := infoFromObject(object["info"])
	info.Title = PreferredTitle(info.Title, StringValue(object["title"]), StringValue(object["name"]))
	info.Name = PreferredTitle(info.Name, StringValue(object["name"]))
	info.Description = PreferredTitle(info.Description, StringValue(object["description"]))
	info.Version = PreferredTitle(info.Version, StringValue(object["version"]))
	return StandardDocument{
		Source:      path,
		Kind:        AsyncAPIKind,
		SpecVersion: StringValue(object["asyncapi"]),
		ID:          StringValue(object["id"]),
		Info:        info,
		Servers:     serversFromObject(object["servers"]),
		Tags:        tagsFromObject(object["tags"]),
		Channels:    channelsFromObject(object["channels"]),
		Operations:  operationsFromObject(object["operations"]),
		Components:  componentsFromObject(object["components"]),
		Extensions:  extensionsFromObject(object),
	}
}

type C4Adapter struct {
	Parser C4Parser
}

func (C4Adapter) Kind() Kind { return C4Kind }

func (a C4Adapter) Detect(object map[string]any) bool {
	parser := a.Parser
	if parser == nil {
		parser = DocOpsC4Parser{}
	}
	_, ok := parser.Parse(object)
	return ok
}

func (a C4Adapter) Adapt(path string, object map[string]any) StandardDocument {
	parser := a.Parser
	if parser == nil {
		parser = DocOpsC4Parser{}
	}
	doc, _ := parser.Parse(object)
	return StandardDocument{
		Source:      path,
		Kind:        C4Kind,
		SpecVersion: doc.Version,
		ID:          doc.ID,
		Info: Info{
			Title:       doc.Title,
			Description: doc.Description,
		},
		Structure:  doc.Structure(),
		C4:         c4Model(doc),
		Extensions: c4Extensions(object, doc),
	}
}

func c4Model(doc C4Document) *C4Model {
	model := &C4Model{
		Elements:      []C4Element{},
		Relationships: []C4Relation{},
		Views:         append([]C4View(nil), doc.Views...),
	}
	for _, person := range doc.People {
		model.Elements = append(model.Elements, c4Element("person", person.ID, person.Name, person.Description, "", "", person.Metadata))
	}
	for _, system := range doc.Systems {
		model.Elements = append(model.Elements, c4Element("softwareSystem", system.ID, system.Name, system.Description, "", "", system.Metadata))
		for _, container := range system.Containers {
			model.Elements = append(model.Elements, c4Element("container", container.ID, container.Name, container.Description, container.Technology, system.ID, container.Metadata))
		}
	}
	for _, rel := range doc.Relationships {
		model.Relationships = append(model.Relationships, C4Relation{
			From:        rel.From,
			To:          rel.To,
			Description: rel.Description,
			Technology:  rel.Technology,
			Properties:  rel.Metadata.Properties,
			Tags:        rel.Metadata.Tags,
			URL:         rel.Metadata.URL,
			Links:       rel.Metadata.Links,
		})
	}
	return model
}

func c4Element(kind, id, name, description, technology, parentID string, meta C4Metadata) C4Element {
	return C4Element{
		ID:          id,
		Name:        name,
		Description: description,
		Technology:  technology,
		Kind:        kind,
		ParentID:    parentID,
		Properties:  meta.Properties,
		Tags:        meta.Tags,
		URL:         meta.URL,
		Links:       meta.Links,
	}
}

// c4Extensions keeps the original format extensions alongside a normalized
// x-docops record of identity, properties, tags, URL and semantic links.
func c4Extensions(object map[string]any, doc C4Document) map[string]any {
	extensions := extensionsFromObject(object)
	if extensions == nil {
		extensions = map[string]any{}
	}
	elements := map[string]any{}
	addElement := func(id, kind, name string, meta C4Metadata) {
		if id == "" {
			id = name
		}
		elements[id] = c4MetadataObject(kind, name, meta)
	}
	for _, person := range doc.People {
		addElement(person.ID, "person", person.Name, person.Metadata)
	}
	for _, system := range doc.Systems {
		addElement(system.ID, "softwareSystem", system.Name, system.Metadata)
		for _, container := range system.Containers {
			addElement(container.ID, "container", container.Name, container.Metadata)
		}
	}
	relationships := make([]any, 0, len(doc.Relationships))
	for _, rel := range doc.Relationships {
		item := c4MetadataObject("relationship", rel.From+" -> "+rel.To, rel.Metadata)
		item["from"] = rel.From
		item["to"] = rel.To
		relationships = append(relationships, item)
	}
	record := c4MetadataObject("workspace", doc.Title, doc.Metadata)
	record["id"] = doc.ID
	record["elements"] = elements
	record["relationships"] = relationships
	extensions["x-docops"] = record
	return extensions
}

func c4MetadataObject(kind, name string, meta C4Metadata) map[string]any {
	object := map[string]any{"kind": kind}
	if name != "" {
		object["name"] = name
	}
	if len(meta.Properties) > 0 {
		object["properties"] = meta.Properties
	}
	if len(meta.Tags) > 0 {
		object["tags"] = append([]string(nil), meta.Tags...)
	}
	if meta.URL != "" {
		object["url"] = meta.URL
	}
	if len(meta.Links) > 0 {
		object["links"] = c4LinksObject(meta.Links)
	}
	return object
}

func c4LinksObject(links []DocOpsLink) []any {
	items := make([]any, 0, len(links))
	for _, link := range links {
		item := map[string]any{"rel": link.Rel, "target": link.Target}
		if link.Title != "" {
			item["title"] = link.Title
		}
		if link.Node != "" {
			item["node"] = link.Node
		}
		items = append(items, item)
	}
	return items
}

type UnknownAdapter struct{}

func (UnknownAdapter) Kind() Kind { return UnknownKind }

func (UnknownAdapter) Detect(map[string]any) bool { return true }

func (UnknownAdapter) Adapt(path string, object map[string]any) StandardDocument {
	info := Info{
		Title:       StringValue(object["title"]),
		Name:        StringValue(object["name"]),
		Description: PreferredTitle(StringValue(object["description"]), StringValue(object["doc"])),
		Version:     StringValue(object["version"]),
	}
	if nested := objectValue(object["info"]); nested != nil {
		info = infoFromObject(nested)
	}
	return StandardDocument{
		Source:     path,
		Kind:       UnknownKind,
		ID:         PreferredTitle(StringValue(object["$id"]), StringValue(object["id"])),
		Info:       info,
		Schema:     schemaFromObject(object),
		Extensions: extensionsFromObject(object),
	}
}

func ParseStandardObject(path string, object map[string]any) StandardDocument {
	return DefaultAdapterRegistry().Adapt(path, object)
}

func ParseObject(path string, object map[string]any) Specification {
	return SpecificationFromStandard(ParseStandardObject(path, object))
}

func objectValue(value any) map[string]any {
	object, _ := value.(map[string]any)
	return object
}

func arrayValue(value any) []any {
	array, _ := value.([]any)
	return array
}

func sortedKeys(object map[string]any) []string {
	keys := make([]string, 0, len(object))
	for key := range object {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func anySlice(value any) []any {
	switch typed := value.(type) {
	case []any:
		return append([]any(nil), typed...)
	case []string:
		values := make([]any, 0, len(typed))
		for _, item := range typed {
			values = append(values, item)
		}
		return values
	default:
		return nil
	}
}

func stringSlice(value any) []string {
	values := make([]string, 0)
	for _, item := range anySlice(value) {
		if text := StringValue(item); text != "" {
			values = append(values, text)
		}
	}
	return values
}

func boolValue(value any) bool {
	boolean, _ := value.(bool)
	return boolean
}

func infoFromObject(value any) Info {
	object := objectValue(value)
	info := Info{
		Title:          StringValue(object["title"]),
		Name:           StringValue(object["name"]),
		Namespace:      StringValue(object["namespace"]),
		Description:    StringValue(object["description"]),
		Version:        StringValue(object["version"]),
		TermsOfService: StringValue(object["termsOfService"]),
	}
	if contact := objectValue(object["contact"]); contact != nil {
		info.Contact = &Contact{
			Name:  StringValue(contact["name"]),
			URL:   StringValue(contact["url"]),
			Email: StringValue(contact["email"]),
		}
	}
	if license := objectValue(object["license"]); license != nil {
		info.License = &License{
			Name: StringValue(license["name"]),
			URL:  StringValue(license["url"]),
		}
	}
	return info
}

func serversFromObject(value any) []Server {
	var servers []Server
	switch typed := value.(type) {
	case []any:
		for _, item := range typed {
			if server := serverFromObject(item); server.URL != "" {
				servers = append(servers, server)
			}
		}
	case map[string]any:
		for _, name := range sortedKeys(typed) {
			server := serverFromObject(typed[name])
			if server.URL == "" {
				server.URL = name
			}
			servers = append(servers, server)
		}
	}
	return servers
}

func serverFromObject(value any) Server {
	object := objectValue(value)
	server := Server{
		URL:         StringValue(object["url"]),
		Description: StringValue(object["description"]),
	}
	if variables := objectValue(object["variables"]); variables != nil {
		server.Variables = make(map[string]ServerVariable, len(variables))
		for _, name := range sortedKeys(variables) {
			variable := objectValue(variables[name])
			server.Variables[name] = ServerVariable{
				Default:     StringValue(variable["default"]),
				Description: StringValue(variable["description"]),
				Enum:        stringSlice(variable["enum"]),
			}
		}
	}
	return server
}

func externalDocsFromObject(value any) *ExternalDocumentation {
	object := objectValue(value)
	if object == nil {
		return nil
	}
	return &ExternalDocumentation{
		Description: StringValue(object["description"]),
		URL:         StringValue(object["url"]),
	}
}

func tagsFromObject(value any) []Tag {
	var tags []Tag
	for _, item := range arrayValue(value) {
		object := objectValue(item)
		if object == nil {
			continue
		}
		tags = append(tags, Tag{
			Name:         StringValue(object["name"]),
			Description:  StringValue(object["description"]),
			ExternalDocs: externalDocsFromObject(object["externalDocs"]),
		})
	}
	return tags
}

func schemaFromObject(value any) *Schema {
	object := objectValue(value)
	if object == nil {
		return nil
	}
	schema := &Schema{
		Type:        StringValue(object["type"]),
		Format:      StringValue(object["format"]),
		Ref:         StringValue(object["$ref"]),
		Title:       StringValue(object["title"]),
		Description: StringValue(object["description"]),
		Default:     object["default"],
		Example:     object["example"],
		Enum:        anySlice(object["enum"]),
		Required:    stringSlice(object["required"]),
		Nullable:    boolValue(object["nullable"]),
	}
	if properties := objectValue(object["properties"]); properties != nil {
		schema.Properties = make(map[string]*Schema, len(properties))
		for _, name := range sortedKeys(properties) {
			schema.Properties[name] = schemaFromObject(properties[name])
		}
	}
	if object["items"] != nil {
		schema.Items = schemaFromObject(object["items"])
	}
	if additional := objectValue(object["additionalProperties"]); additional != nil {
		schema.AdditionalProperties = schemaFromObject(additional)
	}
	return schema
}

func parametersFromObject(value any) []Parameter {
	var parameters []Parameter
	for _, item := range arrayValue(value) {
		if parameter := parameterFromObject(item); parameter.Name != "" {
			parameters = append(parameters, parameter)
		}
	}
	return parameters
}

func parameterFromObject(value any) Parameter {
	object := objectValue(value)
	return Parameter{
		Name:        StringValue(object["name"]),
		In:          StringValue(object["in"]),
		Description: StringValue(object["description"]),
		Required:    boolValue(object["required"]),
		Deprecated:  boolValue(object["deprecated"]),
		Schema:      schemaFromObject(object["schema"]),
		Example:     object["example"],
	}
}

func mediaTypesFromObject(value any) map[string]MediaType {
	object := objectValue(value)
	if object == nil {
		return nil
	}
	mediaTypes := make(map[string]MediaType, len(object))
	for _, name := range sortedKeys(object) {
		definition := objectValue(object[name])
		mediaTypes[name] = MediaType{
			Schema:  schemaFromObject(definition["schema"]),
			Example: definition["example"],
		}
	}
	return mediaTypes
}

func requestBodyFromObject(value any) *RequestBody {
	object := objectValue(value)
	if object == nil {
		return nil
	}
	return &RequestBody{
		Description: StringValue(object["description"]),
		Required:    boolValue(object["required"]),
		Content:     mediaTypesFromObject(object["content"]),
	}
}

func responsesFromObject(value any) map[string]Response {
	object := objectValue(value)
	if object == nil {
		return nil
	}
	responses := make(map[string]Response, len(object))
	for _, code := range sortedKeys(object) {
		definition := objectValue(object[code])
		responses[code] = Response{
			Code:        code,
			Description: StringValue(definition["description"]),
			Content:     mediaTypesFromObject(definition["content"]),
		}
	}
	return responses
}

func operationFromObject(value any) *Operation {
	object := objectValue(value)
	if object == nil {
		return nil
	}
	operation := &Operation{
		ID:           StringValue(object["operationId"]),
		Summary:      StringValue(object["summary"]),
		Description:  StringValue(object["description"]),
		Tags:         stringSlice(object["tags"]),
		Deprecated:   boolValue(object["deprecated"]),
		ExternalDocs: externalDocsFromObject(object["externalDocs"]),
		Parameters:   parametersFromObject(object["parameters"]),
		RequestBody:  requestBodyFromObject(object["requestBody"]),
		Responses:    responsesFromObject(object["responses"]),
	}
	return operation
}

func pathItemsFromObject(value any) []PathItem {
	object := objectValue(value)
	if object == nil {
		return nil
	}
	paths := make([]PathItem, 0, len(object))
	for _, path := range sortedKeys(object) {
		definition := objectValue(object[path])
		item := PathItem{
			Path:        path,
			Summary:     StringValue(definition["summary"]),
			Description: StringValue(definition["description"]),
			Parameters:  parametersFromObject(definition["parameters"]),
		}
		for method, target := range map[string]**Operation{
			"get":     &item.Get,
			"put":     &item.Put,
			"post":    &item.Post,
			"delete":  &item.Delete,
			"options": &item.Options,
			"head":    &item.Head,
			"patch":   &item.Patch,
			"trace":   &item.Trace,
		} {
			*target = operationFromObject(definition[method])
		}
		paths = append(paths, item)
	}
	return paths
}

func operationsFromObject(value any) map[string]Operation {
	object := objectValue(value)
	if object == nil {
		return nil
	}
	operations := make(map[string]Operation, len(object))
	for _, name := range sortedKeys(object) {
		if operation := operationFromObject(object[name]); operation != nil {
			operations[name] = *operation
		}
	}
	return operations
}

func messageTraitsFromObject(value any) []MessageTrait {
	var traits []MessageTrait
	for _, item := range arrayValue(value) {
		object := objectValue(item)
		if object == nil {
			continue
		}
		traits = append(traits, MessageTrait{
			Name:        StringValue(object["name"]),
			Title:       StringValue(object["title"]),
			Summary:     StringValue(object["summary"]),
			Description: StringValue(object["description"]),
			Headers:     schemaFromObject(object["headers"]),
		})
	}
	return traits
}

func messageFromObject(name string, value any) Message {
	object := objectValue(value)
	message := Message{
		Name:        PreferredTitle(StringValue(object["name"]), name),
		Title:       StringValue(object["title"]),
		Summary:     StringValue(object["summary"]),
		Description: StringValue(object["description"]),
		ContentType: StringValue(object["contentType"]),
		Payload:     schemaFromObject(object["payload"]),
		Headers:     schemaFromObject(object["headers"]),
		Traits:      messageTraitsFromObject(object["traits"]),
	}
	return message
}

func messagesFromObject(value any) map[string]Message {
	object := objectValue(value)
	if object == nil {
		return nil
	}
	messages := make(map[string]Message, len(object))
	for _, name := range sortedKeys(object) {
		messages[name] = messageFromObject(name, object[name])
	}
	return messages
}

func channelsFromObject(value any) []Channel {
	object := objectValue(value)
	if object == nil {
		return nil
	}
	channels := make([]Channel, 0, len(object))
	for _, name := range sortedKeys(object) {
		definition := objectValue(object[name])
		channels = append(channels, Channel{
			Name:        name,
			Description: StringValue(definition["description"]),
			Parameters:  parametersFromObject(definition["parameters"]),
			Publish:     operationFromObject(definition["publish"]),
			Subscribe:   operationFromObject(definition["subscribe"]),
			Messages:    messagesFromObject(definition["messages"]),
		})
	}
	return channels
}

func componentsFromObject(value any) Components {
	object := objectValue(value)
	if object == nil {
		return Components{}
	}
	components := Components{
		Schemas:    schemasFromObject(object["schemas"]),
		Parameters: namedParametersFromObject(object["parameters"]),
		Responses:  responsesFromObject(object["responses"]),
		Messages:   messagesFromObject(object["messages"]),
	}
	return components
}

func schemasFromObject(value any) map[string]*Schema {
	object := objectValue(value)
	if object == nil {
		return nil
	}
	schemas := make(map[string]*Schema, len(object))
	for _, name := range sortedKeys(object) {
		schemas[name] = schemaFromObject(object[name])
	}
	return schemas
}

func namedParametersFromObject(value any) map[string]Parameter {
	object := objectValue(value)
	if object == nil {
		return nil
	}
	parameters := make(map[string]Parameter, len(object))
	for _, name := range sortedKeys(object) {
		parameters[name] = parameterFromObject(object[name])
	}
	return parameters
}

func avroFieldsFromObject(value any) []Field {
	var fields []Field
	for _, item := range arrayValue(value) {
		object := objectValue(item)
		if object == nil {
			continue
		}
		fieldType := StringValue(object["type"])
		if fieldType == "" {
			if nested := objectValue(object["type"]); nested != nil {
				fieldType = StringValue(nested["type"])
			}
		}
		fields = append(fields, Field{
			Name:        StringValue(object["name"]),
			Type:        fieldType,
			Description: PreferredTitle(StringValue(object["doc"]), StringValue(object["description"])),
			Default:     object["default"],
		})
	}
	return fields
}

func extensionsFromObject(object map[string]any) map[string]any {
	var extensions map[string]any
	for key, value := range object {
		if !strings.HasPrefix(key, "x-") {
			continue
		}
		if extensions == nil {
			extensions = make(map[string]any)
		}
		extensions[key] = value
	}
	return extensions
}
