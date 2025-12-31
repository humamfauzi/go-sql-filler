package introspect

import (
	"fmt"
)

// TopologySort performs a topological sort on tables based on foreign key dependencies
// Returns tables in the order they should be filled (parent tables first)
func TopologySort(schema *Schema) ([]string, error) {
	// Build adjacency list: table -> tables that depend on it
	graph := make(map[string][]string)
	inDegree := make(map[string]int)

	// Initialize all tables
	for _, table := range schema.Tables {
		if _, exists := graph[table.Name]; !exists {
			graph[table.Name] = []string{}
		}
		if _, exists := inDegree[table.Name]; !exists {
			inDegree[table.Name] = 0
		}
	}

	// Build dependency graph
	for _, table := range schema.Tables {
		for _, fk := range table.ForeignKeys {
			// Skip self-referential foreign keys for now
			if fk.RefTable == table.Name {
				continue
			}

			// RefTable must be filled before this table
			graph[fk.RefTable] = append(graph[fk.RefTable], table.Name)
			inDegree[table.Name]++
		}
	}

	// Kahn's algorithm for topological sort
	var queue []string
	var result []string

	// Find all nodes with no incoming edges
	for tableName, degree := range inDegree {
		if degree == 0 {
			queue = append(queue, tableName)
		}
	}

	// Process queue
	for len(queue) > 0 {
		// Pop from queue
		current := queue[0]
		queue = queue[1:]
		result = append(result, current)

		// For each dependent table
		for _, dependent := range graph[current] {
			inDegree[dependent]--
			if inDegree[dependent] == 0 {
				queue = append(queue, dependent)
			}
		}
	}

	// Check for cycles
	if len(result) != len(schema.Tables) {
		// Find tables involved in cycle
		var cycleParticipants []string
		for tableName, degree := range inDegree {
			if degree > 0 {
				cycleParticipants = append(cycleParticipants, tableName)
			}
		}
		return nil, fmt.Errorf("circular dependency detected among tables: %v", cycleParticipants)
	}

	return result, nil
}

// GetTableByName finds a table in the schema by name
func GetTableByName(schema *Schema, tableName string) *Table {
	for i := range schema.Tables {
		if schema.Tables[i].Name == tableName {
			return &schema.Tables[i]
		}
	}
	return nil
}
