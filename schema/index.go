package schema

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

type Index struct {
	Name    string
	Class   string // UNIQUE | FULLTEXT | SPATIAL
	Type    string // btree, hash, gist, spgist, gin, and brin
	Where   string
	Comment string
	Option  string        // WITH PARSER parser_name
	Fields  []IndexOption // Note: IndexOption's Field maybe the same
}

type IndexOption struct {
	*Field
	Expression string
	Sort       string // DESC, ASC
	Collate    string
	Length     int
	Priority   int
}

// ParseIndexes parse schema indexes
func (schema *Schema) ParseIndexes() []*Index {
	// TODO: Implement this function
	if schema == nil {
		return nil
	}

	indexMap := make(map[string]*Index)

	for _, field := range schema.Fields {
		indexes, err := parseFieldIndexes(field)
		if err != nil {
			continue
		}

		for _, index := range indexes {
			if existing, ok := indexMap[index.Name]; ok {
				// Merge fields from the same index
				existing.Fields = append(existing.Fields, index.Fields...)
				// Update index properties if they're set in the current field
				if index.Class != "" {
					existing.Class = index.Class
				}
				if index.Type != "" {
					existing.Type = index.Type
				}
				if index.Where != "" {
					existing.Where = index.Where
				}
				if index.Comment != "" {
					existing.Comment = index.Comment
				}
				if index.Option != "" {
					existing.Option = index.Option
				}
			} else {
				// Create a new index entry
				idx := &Index{
					Name:    index.Name,
					Class:   index.Class,
					Type:    index.Type,
					Where:   index.Where,
					Comment: index.Comment,
					Option:  index.Option,
					Fields:  index.Fields,
				}
				indexMap[index.Name] = idx
			}
		}
	}

	// Convert map to slice and sort fields by priority
	result := make([]*Index, 0, len(indexMap))
	for _, index := range indexMap {
		// Sort fields by priority
		sort.Slice(index.Fields, func(i, j int) bool {
			return index.Fields[i].Priority < index.Fields[j].Priority
		})
		result = append(result, index)
	}

	return result
}

func (schema *Schema) LookIndex(name string) *Index {
	if schema != nil {
		indexes := schema.ParseIndexes()
		for _, index := range indexes {
			if index.Name == name {
				return index
			}

			for _, field := range index.Fields {
				if field.Name == name {
					return index
				}
			}
		}
	}

	return nil
}

func parseFieldIndexes(field *Field) (indexes []Index, err error) {
	for _, value := range strings.Split(field.Tag.Get("gorm"), ";") {
		if value != "" {
			v := strings.Split(value, ":")
			k := strings.TrimSpace(strings.ToUpper(v[0]))
			if k == "INDEX" || k == "UNIQUEINDEX" {
				var (
					name       string
					tag        = strings.Join(v[1:], ":")
					idx        = strings.IndexByte(tag, ',')
					tagSetting = strings.Join(strings.Split(tag, ",")[1:], ",")
					settings   = ParseTagSetting(tagSetting, ",")
					length, _  = strconv.Atoi(settings["LENGTH"])
				)

				if idx == -1 {
					idx = len(tag)
				}

				name = tag[0:idx]
				if name == "" {
					subName := field.Name
					const key = "COMPOSITE"
					if composite, found := settings[key]; found {
						if len(composite) == 0 || composite == key {
							err = fmt.Errorf(
								"the composite tag of %s.%s cannot be empty",
								field.Schema.Name,
								field.Name)
							return
						}
						subName = composite
					}
					name = field.Schema.namer.IndexName(
						field.Schema.Table, subName)
				}

				if (k == "UNIQUEINDEX") || settings["UNIQUE"] != "" {
					settings["CLASS"] = "UNIQUE"
				}

				priority, err := strconv.Atoi(settings["PRIORITY"])
				if err != nil {
					priority = 10
				}

				indexes = append(indexes, Index{
					Name:    name,
					Class:   settings["CLASS"],
					Type:    settings["TYPE"],
					Where:   settings["WHERE"],
					Comment: settings["COMMENT"],
					Option:  settings["OPTION"],
					Fields: []IndexOption{{
						Field:      field,
						Expression: settings["EXPRESSION"],
						Sort:       settings["SORT"],
						Collate:    settings["COLLATE"],
						Length:     length,
						Priority:   priority,
					}},
				})
			}
		}
	}

	err = nil
	return
}
