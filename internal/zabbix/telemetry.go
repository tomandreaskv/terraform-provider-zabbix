package zabbix

import (
	"encoding/json"
	"strconv"
)

// FlexString holds an enum the server sends as either a number or a numeric
// string. It always goes out as a string, which every Zabbix integer property
// accepts.
type FlexString string

// UnmarshalJSON accepts "3", 3 and null.
func (f *FlexString) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		*f = ""
		return nil
	}
	var s string
	if err := json.Unmarshal(b, &s); err == nil {
		*f = FlexString(s)
		return nil
	}
	var n json.Number
	if err := json.Unmarshal(b, &n); err != nil {
		return err
	}
	*f = FlexString(strconv.FormatFloat(mustFloat(n), 'f', -1, 64))
	return nil
}

func mustFloat(n json.Number) float64 {
	v, _ := n.Float64()
	return v
}

// TelemetryQuery is the "query" object of a telemetry query item (type 24).
// See "Telemetry query" in the item object reference for 8.0.
type TelemetryQuery struct {
	SignalType        FlexString           `json:"signal_type"`
	MetricPointType   FlexString           `json:"metric_point_type,omitempty"`
	Columns           []TelemetryColumn    `json:"columns"`
	AggregatedColumns []TelemetryAggColumn `json:"aggregated_columns"`
	Filter            TelemetryQueryFilter `json:"filter"`
}

// UnmarshalJSON tolerates the empty array ([]) that the API returns for
// "query" on every item type other than telemetry query.
func (q *TelemetryQuery) UnmarshalJSON(b []byte) error {
	if len(b) > 0 && b[0] == '[' {
		*q = TelemetryQuery{}
		return nil
	}
	type plain TelemetryQuery
	return json.Unmarshal(b, (*plain)(q))
}

// TelemetryColumn is a queried column, or a key inside a key-value column.
type TelemetryColumn struct {
	Column       string `json:"column"`
	AttributeKey string `json:"attribute_key,omitempty"`
}

// TelemetryAggColumn is a column reduced to one value by a function.
type TelemetryAggColumn struct {
	Column     string     `json:"column,omitempty"`
	Function   FlexString `json:"function"`
	Parameters []string   `json:"parameters,omitempty"`
	Alias      string     `json:"alias"`
}

// TelemetryQueryFilter is the filter of a telemetry query. eval_formula is
// read-only and left out on purpose.
type TelemetryQueryFilter struct {
	Conditions []TelemetryCondition `json:"conditions"`
	EvalType   FlexString           `json:"evaltype"`
	Formula    string               `json:"formula,omitempty"`
}

// TelemetryCondition is one filter condition.
type TelemetryCondition struct {
	Column       string     `json:"column"`
	AttributeKey string     `json:"attribute_key,omitempty"`
	Operator     FlexString `json:"operator"`
	Value        string     `json:"value,omitempty"`
	FormulaID    string     `json:"formulaid,omitempty"`
}
