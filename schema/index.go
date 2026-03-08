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
	indexesByName := map[string]*Index{}
	indexes := []*Index{}

	for _, field := range schema.Fields {
		if field.TagSettings["INDEX"] != "" || field.TagSettings["UNIQUEINDEX"] != "" {
			fieldIndexes, err := parseFieldIndexes(field)
			if err != nil {
				schema.err = err
				break
			}
			for _, index := range fieldIndexes {
				idx := indexesByName[index.Name]
				if idx == nil {
					idx = &Index{Name: index.Name}
					indexesByName[index.Name] = idx
					indexes = append(indexes, idx)
				}
				idx.Name = index.Name
				if idx.Class == "" {
					idx.Class = index.Class
				}
				if idx.Type == "" {
					idx.Type = index.Type
				}
				if idx.Where == "" {
					idx.Where = index.Where
				}
				if idx.Comment == "" {
					idx.Comment = index.Comment
				}
				if idx.Option == "" {
					idx.Option = index.Option
				}

				idx.Fields = append(idx.Fields, index.Fields...)
				sort.Slice(idx.Fields, func(i, j int) bool {
					return idx.Fields[i].Priority < idx.Fields[j].Priority
				})
			}
		}
	}
	for _, index := range indexes {
		if index.Class == "UNIQUE" && len(index.Fields) == 1 {
			index.Fields[0].Field.UniqueIndex = index.Name
		}
	}
	return indexes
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
	for _, value := range []string{field.TagSettings["INDEX"], field.TagSettings["UNIQUEINDEX"]} {
		if value == "" {
			continue
		}
		
		isUnique := field.TagSettings["UNIQUEINDEX"] != "" && value == field.TagSettings["UNIQUEINDEX"]
		
		// Split by semicolon for multiple indexes
		indexValues := strings.Split(value, ";")
		for _, indexValue := range indexValues {
			indexValue = strings.TrimSpace(indexValue)
			if indexValue == "" {
				continue
			}
			
			// Parse index options
			var (
				indexOption = IndexOption{Field: field}
				indexName   string
				indexType   string
				indexClass  string
				indexWhere  string
				indexComment string
				indexOption2 string
			)
			
			if isUnique {
				indexClass = "UNIQUE"
			}
			
			// Split by comma for options
			parts := strings.Split(indexValue, ",")
			for _, part := range parts {
				part = strings.TrimSpace(part)
				if part == "" {
					continue
				}
				
				// Check if it's a key:value pair
				if strings.Contains(part, ":") {
					kv := strings.SplitN(part, ":", 2)
					key := strings.TrimSpace(strings.ToUpper(kv[0]))
					val := strings.TrimSpace(kv[1])
					
					switch key {
					case "CLASS":
						indexClass = strings.ToUpper(val)
					case "TYPE":
						indexType = strings.ToUpper(val)
					case "WHERE":
						indexWhere = val
					case "COMMENT":
						indexComment = val
					case "OPTION":
						indexOption2 = val
					case "PRIORITY":
						if priority, err := strconv.Atoi(val); err == nil {
							indexOption.Priority = priority
						} else {
							return nil, fmt.Errorf("invalid priority value: %s", val)
						}
					case "SORT":
						indexOption.Sort = strings.ToUpper(val)
					case "COLLATE":
						indexOption.Collate = val
					case "LENGTH":
						if length, err := strconv.Atoi(val); err == nil {
							indexOption.Length = length
						} else {
							return nil, fmt.Errorf("invalid length value: %s", val)
						}
					case "EXPRESSION":
						indexOption.Expression = val
					}
				} else {
					// First part without colon is the index name
					if indexName == "" {
						indexName = part
					}
				}
			}
			
			// If no name specified, use field name
			if indexName == "" {
				indexName = field.Name
			}
			
			indexes = append(indexes, Index{
				Name:    indexName,
				Class:   indexClass,
				Type:    indexType,
				Where:   indexWhere,
				Comment: indexComment,
				Option:  indexOption2,
				Fields:  []IndexOption{indexOption},
			})
		}
	}
	
	return indexes, nil
}
