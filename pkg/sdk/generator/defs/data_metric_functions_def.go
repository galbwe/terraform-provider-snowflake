package defs

import (
	g "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/generator/gen"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/generator/gen/sdkcommons"
)

var dataMetricFunctionColumn = g.NewQueryStruct("DataMetricFunctionColumn").
	Text("ColumnName", g.KeywordOptions().DoubleQuotes().Required()).
	PredefinedQueryStructField("ColumnDataType", "datatypes.DataType", g.ParameterOptions().NoQuotes().NoEquals().Required())

var dataMetricFunctionTableArgument = g.NewQueryStruct("DataMetricFunctionTableArgument").
	Text("ArgName", g.KeywordOptions().DoubleQuotes().Required()).
	ListQueryStructField(
		"Columns",
		dataMetricFunctionColumn,
		g.ParameterOptions().Parentheses().NoEquals(),
	)

var dataMetricFunctionSet = g.NewQueryStruct("DataMetricFunctionSet").
	OptionalTextAssignment("COMMENT", g.ParameterOptions().SingleQuotes()).
	WithValidation(g.AtLeastOneValueSet, "Comment")

var dataMetricFunctionUnset = g.NewQueryStruct("DataMetricFunctionUnset").
	OptionalSQL("COMMENT").
	WithValidation(g.AtLeastOneValueSet, "Comment")

var dataMetricFunctionsDef = g.NewInterface(
	"DataMetricFunctions",
	"DataMetricFunction",
	g.KindOfT[sdkcommons.SchemaObjectIdentifierWithArguments](),
).CreateOperation(
	"https://docs.snowflake.com/en/sql-reference/sql/create-data-metric-function",
	g.NewQueryStruct("CreateDataMetricFunction").
		Create().
		OrReplace().
		OptionalSQL("SECURE").
		SQL("DATA METRIC FUNCTION").
		IfNotExists().
		Identifier("name", g.KindOfT[sdkcommons.SchemaObjectIdentifier](), g.IdentifierOptions().Required()).
		ListQueryStructField(
			"Arguments",
			dataMetricFunctionTableArgument,
			g.ListOptions().MustParentheses(),
		).
		SQL("RETURNS NUMBER").
		PredefinedQueryStructField("ReturnNullValues", "*ReturnNullValues", g.KeywordOptions()).
		OptionalSQL("LANGUAGE SQL").
		OptionalTextAssignment("COMMENT", g.ParameterOptions().SingleQuotes()).
		PredefinedQueryStructField("FunctionDefinition", "string", g.ParameterOptions().NoEquals().SQL("AS").SingleQuotes().Required()).
		WithValidation(g.ValidIdentifier, "name").
		WithValidation(g.ValidateValueSet, "FunctionDefinition").
		WithValidation(g.ConflictingFields, "OrReplace", "IfNotExists"),
).AlterOperation(
	"https://docs.snowflake.com/en/sql-reference/sql/alter-function-dmf",
	g.NewQueryStruct("AlterDataMetricFunction").
		Alter().
		SQL("FUNCTION").
		IfExists().
		Name().
		Identifier("RenameTo", g.KindOfTPointer[sdkcommons.SchemaObjectIdentifier](), g.IdentifierOptions().SQL("RENAME TO")).
		OptionalSQL("SET SECURE").
		OptionalSQL("UNSET SECURE").
		OptionalQueryStructField(
			"Set",
			dataMetricFunctionSet,
			g.ListOptions().SQL("SET"),
		).
		OptionalQueryStructField(
			"Unset",
			dataMetricFunctionUnset,
			g.ListOptions().SQL("UNSET"),
		).
		OptionalSetTags().
		OptionalUnsetTags().
		WithValidation(g.ValidIdentifier, "name").
		WithValidation(g.ValidIdentifierIfSet, "RenameTo").
		WithValidation(g.ExactlyOneValueSet, "RenameTo", "SetSecure", "UnsetSecure", "Set", "Unset", "SetTags", "UnsetTags"),
).DropOperation(
	"https://docs.snowflake.com/en/sql-reference/sql/drop-function",
	g.NewQueryStruct("DropDataMetricFunction").
		Drop().
		SQL("FUNCTION").
		IfExists().
		Name().
		WithValidation(g.ValidIdentifier, "name"),
).ShowOperation(
	"https://docs.snowflake.com/en/sql-reference/sql/show-data-metric-functions",
	g.DbStruct("dataMetricFunctionRow").
		Field("created_on", "string").
		Field("name", "string").
		Field("schema_name", "string").
		Field("is_builtin", "string").
		Field("is_aggregate", "string").
		Field("is_ansi", "string").
		Field("min_num_arguments", "int").
		Field("max_num_arguments", "int").
		Field("arguments", "string").
		Field("description", "string").
		Field("catalog_name", "string").
		Field("is_table_function", "string").
		Field("valid_for_clustering", "string").
		Field("is_secure", "sql.NullString").
		Field("is_external_function", "string").
		Field("language", "string").
		Field("is_memoizable", "sql.NullString").
		Field("is_data_metric", "sql.NullString"),
	g.PlainStruct("DataMetricFunction").
		Field("CreatedOn", "string").
		Field("Name", "string").
		Field("SchemaName", "string").
		Field("IsBuiltin", "bool").
		Field("IsAggregate", "bool").
		Field("IsAnsi", "bool").
		Field("MinNumArguments", "int").
		Field("MaxNumArguments", "int").
		Field("ArgumentsRaw", "string").
		Field("Description", "string").
		Field("CatalogName", "string").
		Field("IsTableFunction", "bool").
		Field("ValidForClustering", "bool").
		Field("IsSecure", "bool").
		Field("IsExternalFunction", "bool").
		Field("Language", "string").
		Field("IsMemoizable", "bool").
		Field("IsDataMetric", "bool"),
	g.NewQueryStruct("ShowDataMetricFunctions").
		Show().
		SQL("DATA METRIC FUNCTIONS").
		OptionalLike().
		OptionalIn().
		OptionalStartsWith(),
).ShowByIdOperationWithFiltering(
	g.ShowByIDLikeFiltering,
).DescribeOperation(
	g.DescriptionMappingKindSlice,
	"https://docs.snowflake.com/en/sql-reference/sql/desc-function",
	g.DbStruct("dataMetricFunctionDetailRow").
		Field("property", "string").
		Field("value", "sql.NullString"),
	g.PlainStruct("DataMetricFunctionDetail").
		Text("Property").
		OptionalText("Value"),
	g.NewQueryStruct("DescribeDataMetricFunction").
		Describe().
		SQL("FUNCTION").
		Name().
		WithValidation(g.ValidIdentifier, "name"),
)
