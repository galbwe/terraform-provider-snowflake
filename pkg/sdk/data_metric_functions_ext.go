package sdk

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

func (v *DataMetricFunction) ID() SchemaObjectIdentifierWithArguments {
	arguments := strings.TrimLeft(v.ArgumentsRaw, v.Name)
	returnIndex := strings.Index(arguments, ") RETURN ")
	parsedArguments, err := ParseFunctionAndProcedureArguments(arguments[:returnIndex+1])
	if err != nil {
		return SchemaObjectIdentifierWithArguments{}
	}
	argTypes := make([]DataType, len(parsedArguments))
	for i, a := range parsedArguments {
		argTypes[i] = DataType(a.ArgType)
	}
	return NewSchemaObjectIdentifierWithArguments(v.CatalogName, v.SchemaName, v.Name, argTypes...)
}

// DataMetricFunctionDetails contains aggregated describe results for the given data metric function.
type DataMetricFunctionDetails struct {
	Signature    string
	Returns      string
	Language     string
	Body         *string
	NullHandling *string
	Volatility   *string
	ReturnNotNull bool
}

func dataMetricFunctionDetailsFromRows(rows []DataMetricFunctionDetail) (*DataMetricFunctionDetails, error) {
	v := &DataMetricFunctionDetails{}
	var errs []error
	for _, row := range rows {
		switch row.Property {
		case "signature":
			errs = append(errs, row.setStringValueOrError("signature", &v.Signature))
		case "returns":
			errs = append(errs, row.setStringValueOrError("returns", &v.Returns))
		case "language":
			errs = append(errs, row.setStringValueOrError("language", &v.Language))
		case "null handling":
			v.NullHandling = row.Value
		case "volatility":
			v.Volatility = row.Value
		case "body":
			v.Body = row.Value
		}
	}
	if e := errors.Join(errs...); e != nil {
		return nil, e
	}

	v.ReturnNotNull = strings.Contains(v.Returns, "NOT NULL")

	return v, errors.Join(errs...)
}

func (v *dataMetricFunctions) DescribeDetails(ctx context.Context, id SchemaObjectIdentifierWithArguments) (*DataMetricFunctionDetails, error) {
	rows, err := v.Describe(ctx, id)
	if err != nil {
		return nil, err
	}
	return dataMetricFunctionDetailsFromRows(rows)
}

func (d *DataMetricFunctionDetail) setStringValueOrError(property string, field *string) error {
	if d.Value == nil {
		return fmt.Errorf("value expected for field %s", property)
	}
	*field = *d.Value
	return nil
}

func (d *DataMetricFunctionDetail) setOptionalBoolValueOrError(property string, field **bool) error {
	if d.Value != nil && *d.Value != "" {
		v, err := strconv.ParseBool(*d.Value)
		if err != nil {
			return fmt.Errorf("invalid value for field %s, err: %w", property, err)
		}
		*field = Bool(v)
	}
	return nil
}

func NewCreateDataMetricFunctionRequestDefinitionWrapped(
	name SchemaObjectIdentifier,
	arguments []DataMetricFunctionTableArgumentRequest,
	functionDefinition string,
) *CreateDataMetricFunctionRequest {
	s := CreateDataMetricFunctionRequest{}
	s.name = name
	s.Arguments = arguments
	s.FunctionDefinition = fmt.Sprintf(`$$%s$$`, functionDefinition)
	return &s
}
