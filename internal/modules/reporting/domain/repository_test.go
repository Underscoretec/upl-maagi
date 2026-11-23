package domain

import (
	"testing"

	"maagi/internal/shared/domain"
)

func TestReportFilters_SetDefaults(t *testing.T) {
	tests := []struct {
		name     string
		filters  *ReportFilters
		expected *ReportFilters
	}{
		{
			name: "empty filters get defaults",
			filters: &ReportFilters{
				TenantID: domain.NewID(),
			},
			expected: &ReportFilters{
				TenantID:  domain.NewID(),
				Limit:     DefaultLimit,
				SortOrder: DefaultSortOrder,
				SortBy:    "created_at",
			},
		},
		{
			name: "zero limit gets default",
			filters: &ReportFilters{
				TenantID: domain.NewID(),
				Limit:    0,
				SortBy:   "name",
			},
			expected: &ReportFilters{
				TenantID:  domain.NewID(),
				Limit:     DefaultLimit,
				SortOrder: DefaultSortOrder,
				SortBy:    "name",
			},
		},
		{
			name: "excessive limit gets capped",
			filters: &ReportFilters{
				TenantID: domain.NewID(),
				Limit:    2000,
			},
			expected: &ReportFilters{
				TenantID:  domain.NewID(),
				Limit:     DefaultMaxLimit,
				SortOrder: DefaultSortOrder,
				SortBy:    "created_at",
			},
		},
		{
			name: "existing values preserved",
			filters: &ReportFilters{
				TenantID:  domain.NewID(),
				Limit:     50,
				SortOrder: SortDirectionAsc,
				SortBy:    "name",
			},
			expected: &ReportFilters{
				TenantID:  domain.NewID(),
				Limit:     50,
				SortOrder: SortDirectionAsc,
				SortBy:    "name",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.filters.SetDefaults()

			if tt.filters.Limit != tt.expected.Limit {
				t.Errorf("Limit = %v, want %v", tt.filters.Limit, tt.expected.Limit)
			}
			if tt.filters.SortOrder != tt.expected.SortOrder {
				t.Errorf("SortOrder = %v, want %v", tt.filters.SortOrder, tt.expected.SortOrder)
			}
			if tt.filters.SortBy != tt.expected.SortBy {
				t.Errorf("SortBy = %v, want %v", tt.filters.SortBy, tt.expected.SortBy)
			}
		})
	}
}

func TestExecutionFilters_SetDefaults(t *testing.T) {
	tests := []struct {
		name     string
		filters  *ExecutionFilters
		expected *ExecutionFilters
	}{
		{
			name: "empty filters get defaults",
			filters: &ExecutionFilters{
				TenantID: domain.NewID(),
			},
			expected: &ExecutionFilters{
				TenantID:  domain.NewID(),
				Limit:     DefaultLimit,
				SortOrder: DefaultSortOrder,
				SortBy:    "started_at",
			},
		},
		{
			name: "zero limit gets default",
			filters: &ExecutionFilters{
				TenantID: domain.NewID(),
				Limit:    0,
			},
			expected: &ExecutionFilters{
				TenantID:  domain.NewID(),
				Limit:     DefaultLimit,
				SortOrder: DefaultSortOrder,
				SortBy:    "started_at",
			},
		},
		{
			name: "excessive limit gets capped",
			filters: &ExecutionFilters{
				TenantID: domain.NewID(),
				Limit:    5000,
			},
			expected: &ExecutionFilters{
				TenantID:  domain.NewID(),
				Limit:     DefaultMaxLimit,
				SortOrder: DefaultSortOrder,
				SortBy:    "started_at",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.filters.SetDefaults()

			if tt.filters.Limit != tt.expected.Limit {
				t.Errorf("Limit = %v, want %v", tt.filters.Limit, tt.expected.Limit)
			}
			if tt.filters.SortOrder != tt.expected.SortOrder {
				t.Errorf("SortOrder = %v, want %v", tt.filters.SortOrder, tt.expected.SortOrder)
			}
			if tt.filters.SortBy != tt.expected.SortBy {
				t.Errorf("SortBy = %v, want %v", tt.filters.SortBy, tt.expected.SortBy)
			}
		})
	}
}

func TestDashboardFilters_SetDefaults(t *testing.T) {
	tests := []struct {
		name     string
		filters  *DashboardFilters
		expected *DashboardFilters
	}{
		{
			name: "empty filters get defaults",
			filters: &DashboardFilters{
				TenantID: domain.NewID(),
			},
			expected: &DashboardFilters{
				TenantID:  domain.NewID(),
				Limit:     DefaultLimit,
				SortOrder: DefaultSortOrder,
				SortBy:    "created_at",
			},
		},
		{
			name: "custom values preserved",
			filters: &DashboardFilters{
				TenantID:  domain.NewID(),
				Limit:     100,
				SortOrder: SortDirectionAsc,
				SortBy:    "name",
			},
			expected: &DashboardFilters{
				TenantID:  domain.NewID(),
				Limit:     100,
				SortOrder: SortDirectionAsc,
				SortBy:    "name",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.filters.SetDefaults()

			if tt.filters.Limit != tt.expected.Limit {
				t.Errorf("Limit = %v, want %v", tt.filters.Limit, tt.expected.Limit)
			}
			if tt.filters.SortOrder != tt.expected.SortOrder {
				t.Errorf("SortOrder = %v, want %v", tt.filters.SortOrder, tt.expected.SortOrder)
			}
			if tt.filters.SortBy != tt.expected.SortBy {
				t.Errorf("SortBy = %v, want %v", tt.filters.SortBy, tt.expected.SortBy)
			}
		})
	}
}

func TestTemplateFilters_SetDefaults(t *testing.T) {
	tests := []struct {
		name     string
		filters  *TemplateFilters
		expected *TemplateFilters
	}{
		{
			name: "empty filters get defaults",
			filters: &TemplateFilters{
				TenantID: domain.NewID(),
			},
			expected: &TemplateFilters{
				TenantID:  domain.NewID(),
				Limit:     DefaultLimit,
				SortOrder: DefaultSortOrder,
				SortBy:    "created_at",
			},
		},
		{
			name: "negative limit gets default",
			filters: &TemplateFilters{
				TenantID: domain.NewID(),
				Limit:    -10,
			},
			expected: &TemplateFilters{
				TenantID:  domain.NewID(),
				Limit:     DefaultLimit,
				SortOrder: DefaultSortOrder,
				SortBy:    "created_at",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.filters.SetDefaults()

			if tt.filters.Limit != tt.expected.Limit {
				t.Errorf("Limit = %v, want %v", tt.filters.Limit, tt.expected.Limit)
			}
			if tt.filters.SortOrder != tt.expected.SortOrder {
				t.Errorf("SortOrder = %v, want %v", tt.filters.SortOrder, tt.expected.SortOrder)
			}
			if tt.filters.SortBy != tt.expected.SortBy {
				t.Errorf("SortBy = %v, want %v", tt.filters.SortBy, tt.expected.SortBy)
			}
		})
	}
}

func TestDefaultConstants(t *testing.T) {
	if DefaultLimit != 20 {
		t.Errorf("DefaultLimit = %v, want %v", DefaultLimit, 20)
	}

	if DefaultMaxLimit != 1000 {
		t.Errorf("DefaultMaxLimit = %v, want %v", DefaultMaxLimit, 1000)
	}

	if DefaultSortOrder != SortDirectionDesc {
		t.Errorf("DefaultSortOrder = %v, want %v", DefaultSortOrder, SortDirectionDesc)
	}
}

func TestDataSourceType_Constants(t *testing.T) {
	tests := []struct {
		name     string
		value    DataSourceType
		expected string
	}{
		{"table type", DataSourceTypeTable, "table"},
		{"view type", DataSourceTypeView, "view"},
		{"query type", DataSourceTypeQuery, "query"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.value) != tt.expected {
				t.Errorf("%s = %v, want %v", tt.name, tt.value, tt.expected)
			}
		})
	}
}

func TestFieldType_Constants(t *testing.T) {
	tests := []struct {
		name     string
		value    FieldType
		expected string
	}{
		{"string type", FieldTypeString, "string"},
		{"number type", FieldTypeNumber, "number"},
		{"integer type", FieldTypeInteger, "integer"},
		{"boolean type", FieldTypeBoolean, "boolean"},
		{"date type", FieldTypeDate, "date"},
		{"datetime type", FieldTypeDateTime, "datetime"},
		{"time type", FieldTypeTime, "time"},
		{"money type", FieldTypeMoney, "money"},
		{"uuid type", FieldTypeUUID, "uuid"},
		{"json type", FieldTypeJSON, "json"},
		{"array type", FieldTypeArray, "array"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.value) != tt.expected {
				t.Errorf("%s = %v, want %v", tt.name, tt.value, tt.expected)
			}
		})
	}
}

func TestConstraintType_Constants(t *testing.T) {
	tests := []struct {
		name     string
		value    ConstraintType
		expected string
	}{
		{"min length", ConstraintTypeMinLength, "min_length"},
		{"max length", ConstraintTypeMaxLength, "max_length"},
		{"min value", ConstraintTypeMinValue, "min_value"},
		{"max value", ConstraintTypeMaxValue, "max_value"},
		{"pattern", ConstraintTypePattern, "pattern"},
		{"enum", ConstraintTypeEnum, "enum"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.value) != tt.expected {
				t.Errorf("%s = %v, want %v", tt.name, tt.value, tt.expected)
			}
		})
	}
}

func TestRelationshipType_Constants(t *testing.T) {
	tests := []struct {
		name     string
		value    RelationshipType
		expected string
	}{
		{"one to one", RelationshipTypeOneToOne, "one_to_one"},
		{"one to many", RelationshipTypeOneToMany, "one_to_many"},
		{"many to one", RelationshipTypeManyToOne, "many_to_one"},
		{"many to many", RelationshipTypeManyToMany, "many_to_many"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.value) != tt.expected {
				t.Errorf("%s = %v, want %v", tt.name, tt.value, tt.expected)
			}
		})
	}
}

func TestDataSource_Structure(t *testing.T) {
	// Test that DataSource struct has the expected fields
	ds := DataSource{
		Name:        "test_table",
		DisplayName: "Test Table",
		Description: "A test table",
		Type:        DataSourceTypeTable,
		Fields: []DataSourceField{
			{
				Name:         "id",
				DisplayName:  "ID",
				Type:         FieldTypeUUID,
				Description:  "Primary key",
				IsPrimaryKey: true,
			},
		},
		Relationships: []DataSourceRelationship{
			{
				Type:         RelationshipTypeOneToMany,
				TargetSource: "related_table",
				LocalField:   "id",
				ForeignField: "parent_id",
			},
		},
		Permissions: []string{"read", "write"},
	}

	if ds.Name != "test_table" {
		t.Errorf("Name = %v, want %v", ds.Name, "test_table")
	}

	if ds.Type != DataSourceTypeTable {
		t.Errorf("Type = %v, want %v", ds.Type, DataSourceTypeTable)
	}

	if len(ds.Fields) != 1 {
		t.Errorf("Fields length = %v, want %v", len(ds.Fields), 1)
	}

	if ds.Fields[0].IsPrimaryKey != true {
		t.Errorf("Fields[0].IsPrimaryKey = %v, want %v", ds.Fields[0].IsPrimaryKey, true)
	}

	if len(ds.Relationships) != 1 {
		t.Errorf("Relationships length = %v, want %v", len(ds.Relationships), 1)
	}

	if ds.Relationships[0].Type != RelationshipTypeOneToMany {
		t.Errorf("Relationships[0].Type = %v, want %v", ds.Relationships[0].Type, RelationshipTypeOneToMany)
	}
}

func TestDataSourceField_Structure(t *testing.T) {
	field := DataSourceField{
		Name:         "email",
		DisplayName:  "Email Address",
		Type:         FieldTypeString,
		Description:  "User email address",
		IsNullable:   false,
		IsPrimaryKey: false,
		IsForeignKey: true,
		ForeignTable: "users",
		DefaultValue: "no-reply@example.com",
		Constraints: []FieldConstraint{
			{
				Type:  ConstraintTypePattern,
				Value: "^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\\.[a-zA-Z]{2,}$",
			},
		},
	}

	if field.Type != FieldTypeString {
		t.Errorf("Type = %v, want %v", field.Type, FieldTypeString)
	}

	if field.IsForeignKey != true {
		t.Errorf("IsForeignKey = %v, want %v", field.IsForeignKey, true)
	}

	if field.ForeignTable != "users" {
		t.Errorf("ForeignTable = %v, want %v", field.ForeignTable, "users")
	}

	if len(field.Constraints) != 1 {
		t.Errorf("Constraints length = %v, want %v", len(field.Constraints), 1)
	}

	if field.Constraints[0].Type != ConstraintTypePattern {
		t.Errorf("Constraints[0].Type = %v, want %v", field.Constraints[0].Type, ConstraintTypePattern)
	}
}