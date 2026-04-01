package processor

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// SortTransform returns a Transform that sorts records by the given field.
// If descending is true, the sort order is reversed.
func SortTransform(field string, descending bool) Transform {
	return func(records []Record) []Record {
		sorted := make([]Record, len(records))
		copy(sorted, records)

		sort.SliceStable(sorted, func(i, j int) bool {
			vi := fieldValue(sorted[i], field)
			vj := fieldValue(sorted[j], field)

			less := compareValues(vi, vj)
			if descending {
				return !less
			}
			return less
		})

		return sorted
	}
}

// MapTransform returns a Transform that applies fn to every record,
// allowing field renames or value transformations.
func MapTransform(fn func(Record) Record) Transform {
	return func(records []Record) []Record {
		out := make([]Record, len(records))
		for i, r := range records {
			out[i] = fn(r)
		}
		return out
	}
}

// SelectFieldsTransform returns a Transform that keeps only the specified fields.
func SelectFieldsTransform(fields []string) Transform {
	fieldSet := make(map[string]struct{}, len(fields))
	for _, f := range fields {
		fieldSet[f] = struct{}{}
	}
	return func(records []Record) []Record {
		out := make([]Record, len(records))
		for i, r := range records {
			row := make(Record, len(fields))
			for _, f := range fields {
				if v, ok := r[f]; ok {
					row[f] = v
				}
			}
			out[i] = row
		}
		return out
	}
}

// RenameFieldTransform returns a Transform that renames oldName to newName in every record.
func RenameFieldTransform(oldName, newName string) Transform {
	return func(records []Record) []Record {
		out := make([]Record, len(records))
		for i, r := range records {
			row := make(Record, len(r))
			for k, v := range r {
				if k == oldName {
					row[newName] = v
				} else {
					row[k] = v
				}
			}
			out[i] = row
		}
		return out
	}
}

// DropFieldTransform returns a Transform that removes the named field from every record.
func DropFieldTransform(field string) Transform {
	return func(records []Record) []Record {
		out := make([]Record, len(records))
		for i, r := range records {
			row := make(Record, len(r)-1)
			for k, v := range r {
				if k != field {
					row[k] = v
				}
			}
			out[i] = row
		}
		return out
	}
}

// DeduplicateTransform returns a Transform that removes duplicate records based on the given key field.
func DeduplicateTransform(keyField string) Transform {
	return func(records []Record) []Record {
		seen := make(map[string]struct{})
		var out []Record
		for _, r := range records {
			key := fmt.Sprintf("%v", r[keyField])
			if _, exists := seen[key]; !exists {
				seen[key] = struct{}{}
				out = append(out, r)
			}
		}
		return out
	}
}

// AggregateTransform returns a Transform that groups records by groupField and
// sums the valueField for each group, returning one record per group.
func AggregateTransform(groupField, valueField string) Transform {
	return func(records []Record) []Record {
		sums := make(map[string]float64)
		counts := make(map[string]int)
		order := []string{}

		for _, r := range records {
			key := fmt.Sprintf("%v", r[groupField])
			if _, seen := sums[key]; !seen {
				order = append(order, key)
			}
			val := toFloat(r[valueField])
			sums[key] += val
			counts[key]++
		}

		out := make([]Record, 0, len(sums))
		for _, key := range order {
			out = append(out, Record{
				groupField: key,
				valueField: sums[key],
				"count":     counts[key],
				"average":   sums[key] / float64(counts[key]),
			})
		}
		return out
	}
}

// NormalizeStringTransform returns a Transform that trims and lowercases the specified string fields.
func NormalizeStringTransform(fields []string) Transform {
	fieldSet := make(map[string]struct{}, len(fields))
	for _, f := range fields {
		fieldSet[f] = struct{}{}
	}
	return func(records []Record) []Record {
		out := make([]Record, len(records))
		for i, r := range records {
			row := make(Record, len(r))
			for k, v := range r {
				if _, ok := fieldSet[k]; ok {
					if s, ok := v.(string); ok {
						row[k] = strings.TrimSpace(strings.ToLower(s))
						continue
					}
				}
				row[k] = v
			}
			out[i] = row
		}
		return out
	}
}

// --- helpers ---

func fieldValue(r Record, field string) interface{} {
	if v, ok := r[field]; ok {
		return v
	}
	return nil
}

func compareValues(a, b interface{}) bool {
	// Try numeric comparison first
	fa, aIsNum := toFloatOk(a)
	fb, bIsNum := toFloatOk(b)
	if aIsNum && bIsNum {
		return fa < fb
	}
	// Fall back to string comparison
	return fmt.Sprintf("%v", a) < fmt.Sprintf("%v", b)
}

func toFloat(v interface{}) float64 {
	f, _ := toFloatOk(v)
	return f
}

func toFloatOk(v interface{}) (float64, bool) {
	switch t := v.(type) {
	case float64:
		return t, true
	case float32:
		return float64(t), true
	case int:
		return float64(t), true
	case int64:
		return float64(t), true
	case string:
		f, err := strconv.ParseFloat(t, 64)
		if err == nil {
			return f, true
		}
	}
	return 0, false
}
